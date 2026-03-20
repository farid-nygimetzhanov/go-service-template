package safeutil

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"go-service-template/pkg/traceutil"
)

const defaultShutdownTimeout = 5 * time.Minute

type Func func(ctx context.Context) error

type GracefullyShutdown struct {
	mu              sync.Mutex
	ctx             context.Context
	errGroup        *errgroup.Group
	closeFunctions  []Func
	shutdownTimeout time.Duration
}

func NewGracefullyShutdown(parentCtx context.Context) *GracefullyShutdown {
	g, ctx := errgroup.WithContext(parentCtx)

	gfl := &GracefullyShutdown{
		ctx:             ctx,
		errGroup:        g,
		shutdownTimeout: defaultShutdownTimeout,
	}

	gfl.Go(gfl.listenerOS)
	gfl.Go(gfl.killer)

	return gfl
}

// WithShutdownTimeout устанавливает таймаут для graceful shutdown.
func (gfl *GracefullyShutdown) WithShutdownTimeout(timeout time.Duration) *GracefullyShutdown {
	gfl.shutdownTimeout = timeout
	return gfl
}

// Go запускает goroutine с recover от panic.
func (gfl *GracefullyShutdown) Go(fn func() error) {
	gfl.GoContext(func(_ context.Context) error {
		return fn()
	})
}

// GoContext запускает goroutine с контекстом и recover от panic.
func (gfl *GracefullyShutdown) GoContext(fn func(ctx context.Context) error) {
	gfl.errGroup.Go(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
				slog.Error("panic recovered", //nolint:sloglint
					"error", r,
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
				)
			}
		}()
		return fn(gfl.ctx)
	})
}

// Wait блокируется до завершения всех goroutines.
func (gfl *GracefullyShutdown) Wait() {
	if err := gfl.errGroup.Wait(); err != nil {
		slog.Error("application shutdown with error", "error", err.Error())
	}
}

// MustClose регистрирует функцию, которая будет вызвана при shutdown.
func (gfl *GracefullyShutdown) MustClose(f Func) {
	gfl.mu.Lock()
	defer gfl.mu.Unlock()
	gfl.closeFunctions = append(gfl.closeFunctions, f)
}

func (gfl *GracefullyShutdown) listenerOS() error {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer signal.Stop(ch)

	select {
	case <-gfl.ctx.Done():
		return nil
	case sig := <-ch:
		slog.Info("received OS signal", "signal", sig.String())
		return fmt.Errorf("received signal: %s", sig.String())
	}
}

func (gfl *GracefullyShutdown) killer() error {
	<-gfl.ctx.Done()

	slog.Info("shutdown started")

	ctx, cancel := context.WithTimeout(context.Background(), gfl.shutdownTimeout)
	defer cancel()

	if err := gfl.close(ctx); err != nil {
		slog.Error("shutdown completed with errors", "error", err)
		return nil
	}

	slog.Info("shutdown completed successfully")
	return nil
}

func (gfl *GracefullyShutdown) close(ctx context.Context) error {
	gfl.mu.Lock()
	funcs := slices.Clone(gfl.closeFunctions)
	gfl.mu.Unlock()

	if len(funcs) == 0 {
		return nil
	}

	var (
		mu   sync.Mutex
		errs []string
		wg   sync.WaitGroup
	)

	for _, f := range funcs {
		wg.Add(1)
		go func(fn Func) {
			defer wg.Done()
			if err := fn(ctx); err != nil {
				mu.Lock()
				errs = append(errs, err.Error())
				mu.Unlock()
			}
		}(f)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		return fmt.Errorf("shutdown timeout: %w", ctx.Err())
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %s", strings.Join(errs, "; "))
	}
	return nil
}
