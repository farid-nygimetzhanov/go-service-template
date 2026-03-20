package boot

import (
	"context"
	"log/slog"
	"runtime"

	"go-service-template/config"

	"github.com/grafana/pyroscope-go"
)

// InitPyroscope инициализирует Pyroscope profiler
// Возвращает функцию остановки для graceful shutdown
func InitPyroscope(cfg *config.Config) func(ctx context.Context) error {
	if !cfg.Pyroscope.Enabled {
		return func(_ context.Context) error { return nil }
	}

	if cfg.Pyroscope.ProfileMutex {
		runtime.SetMutexProfileFraction(5)
	}

	if cfg.Pyroscope.ProfileBlock {
		runtime.SetBlockProfileRate(5)
	}

	profileTypes := buildProfileTypes(cfg.Pyroscope)

	profiler, err := pyroscope.Start(pyroscope.Config{
		ApplicationName:   cfg.ServiceName,
		ServerAddress:     cfg.Pyroscope.ServerAddress,
		BasicAuthUser:     cfg.Pyroscope.BasicAuthUser,
		BasicAuthPassword: cfg.Pyroscope.BasicAuthPassword,
		Tags: map[string]string{
			"environment": cfg.Environment,
			"service":     cfg.ServiceName,
		},
		ProfileTypes: profileTypes,
	})
	if err != nil {
		slog.Error("failed to start Pyroscope profiler", "error", err)
		return func(_ context.Context) error { return nil }
	}

	slog.Info("Pyroscope profiler started", "server", cfg.Pyroscope.ServerAddress)

	return func(ctx context.Context) error {
		slog.InfoContext(ctx, "stopping Pyroscope profiler...")

		err := profiler.Stop()
		if err != nil {
			slog.ErrorContext(ctx, "failed to stop Pyroscope profiler", "error", err)
			return err
		}

		slog.InfoContext(ctx, "Pyroscope profiler stopped")

		return nil
	}
}

func buildProfileTypes(cfg config.PyroscopeConfig) []pyroscope.ProfileType {
	var types []pyroscope.ProfileType

	if cfg.ProfileCPU {
		types = append(types, pyroscope.ProfileCPU)
	}

	if cfg.ProfileHeap {
		types = append(types,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileInuseSpace,
		)
	}

	if cfg.ProfileGoroutine {
		types = append(types, pyroscope.ProfileGoroutines)
	}

	if cfg.ProfileMutex {
		types = append(types,
			pyroscope.ProfileMutexCount,
			pyroscope.ProfileMutexDuration,
		)
	}

	if cfg.ProfileBlock {
		types = append(types,
			pyroscope.ProfileBlockCount,
			pyroscope.ProfileBlockDuration,
		)
	}

	// По умолчанию CPU профилирование
	if len(types) == 0 {
		types = append(types, pyroscope.ProfileCPU)
	}

	return types
}
