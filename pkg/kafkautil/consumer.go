package kafkautil

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// CommitStrategy стратегия коммита сообщений
type CommitStrategy int

const (
	// AtLeastOnce коммит только при успешной обработке, retry при ошибке
	AtLeastOnce CommitStrategy = iota
	// AtMostOnce коммит всегда, ошибка обработки → лог
	AtMostOnce
)

// Resolver извлекает ключ роутинга из сообщения
type Resolver func(msg kafka.Message) string

// MessageHandler функция-обработчик сообщения из Kafka
type MessageHandler func(ctx context.Context, msg kafka.Message) error

// ConsumerConfig конфигурация Kafka consumer
type ConsumerConfig struct {
	Brokers        []string
	Topic          string
	GroupID        string
	MinBytes       int
	MaxBytes       int
	MaxWait        time.Duration
	CommitInterval time.Duration
}

// Option функциональная опция для настройки Consumer
type Option func(*Consumer)

// WithCommitStrategy задаёт стратегию коммита
func WithCommitStrategy(strategy CommitStrategy) Option {
	return func(c *Consumer) {
		c.commitStrategy = strategy
	}
}

// WithMaxRetries задаёт максимальное количество retry при AtLeastOnce
func WithMaxRetries(n int) Option {
	return func(c *Consumer) {
		c.maxRetries = n
	}
}

// WithRetryInterval задаёт интервал между retry
func WithRetryInterval(d time.Duration) Option {
	return func(c *Consumer) {
		c.retryInterval = d
	}
}

// WithWorkers задаёт количество параллельных обработчиков (дефолт 1 — последовательно)
func WithWorkers(n int) Option {
	return func(c *Consumer) {
		if n > 0 {
			c.workers = n
		}
	}
}

type matchHandler struct {
	match   string
	handler MessageHandler
}

type funcHandler struct {
	fn      func(key string) bool
	handler MessageHandler
}

// Consumer слушает топик, роутит сообщения через resolver в нужный handler
type Consumer struct {
	reader         *kafka.Reader
	resolver       Resolver
	exactHandlers  map[string]MessageHandler
	prefixHandlers []matchHandler
	suffixHandlers []matchHandler
	funcHandlers   []funcHandler

	commitStrategy CommitStrategy
	maxRetries     int
	retryInterval  time.Duration
	workers        int
}

const (
	defaultMinBytes       = 1e3  // 1KB
	defaultMaxBytes       = 10e6 // 10MB
	defaultMaxWait        = 250 * time.Millisecond
	defaultCommitInterval = time.Second
	defaultMaxRetries     = 3
	defaultRetryInterval  = 1 * time.Second
	defaultWorkers        = 1
	backoffMin            = 1 * time.Second
	backoffMax            = 30 * time.Second
	commitTickInterval    = 500 * time.Millisecond
)

// NewConsumer создаёт новый Kafka consumer
func NewConsumer(cfg ConsumerConfig, opts ...Option) *Consumer {
	readerConfig := kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.Topic,
		GroupID:        cfg.GroupID,
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		CommitInterval: cfg.CommitInterval,
	}

	if readerConfig.MinBytes == 0 {
		readerConfig.MinBytes = defaultMinBytes
	}
	if readerConfig.MaxBytes == 0 {
		readerConfig.MaxBytes = defaultMaxBytes
	}
	if readerConfig.MaxWait == 0 {
		readerConfig.MaxWait = defaultMaxWait
	}
	if readerConfig.CommitInterval == 0 {
		readerConfig.CommitInterval = defaultCommitInterval
	}

	c := &Consumer{
		reader:         kafka.NewReader(readerConfig),
		exactHandlers:  make(map[string]MessageHandler),
		commitStrategy: AtLeastOnce,
		maxRetries:     defaultMaxRetries,
		retryInterval:  defaultRetryInterval,
		workers:        defaultWorkers,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// SetupRoutes конфигурирует resolver и handlers через callback-функцию
func (c *Consumer) SetupRoutes(setup func(c *Consumer)) {
	setup(c)
}

// SetResolver устанавливает функцию извлечения ключа роутинга из сообщения
func (c *Consumer) SetResolver(resolver Resolver) {
	c.resolver = resolver
}

// Handle регистрирует обработчик для точного совпадения ключа
func (c *Consumer) Handle(key string, handler MessageHandler) {
	c.exactHandlers[strings.ToUpper(key)] = handler
}

// HandlePrefix регистрирует обработчик для всех ключей с указанным префиксом
func (c *Consumer) HandlePrefix(prefix string, handler MessageHandler) {
	c.prefixHandlers = append(c.prefixHandlers, matchHandler{
		match:   strings.ToUpper(prefix),
		handler: handler,
	})
}

// HandleSuffix регистрирует обработчик для всех ключей с указанным суффиксом
func (c *Consumer) HandleSuffix(suffix string, handler MessageHandler) {
	c.suffixHandlers = append(c.suffixHandlers, matchHandler{
		match:   strings.ToUpper(suffix),
		handler: handler,
	})
}

// HandleFunc регистрирует обработчик с кастомной логикой совпадения
func (c *Consumer) HandleFunc(fn func(key string) bool, handler MessageHandler) {
	c.funcHandlers = append(c.funcHandlers, funcHandler{
		fn:      fn,
		handler: handler,
	})
}

// Listen запускает цикл чтения сообщений и роутинг
func (c *Consumer) Listen(ctx context.Context) error {
	if c.workers > 1 {
		return c.listenParallel(ctx)
	}
	return c.listenSequential(ctx)
}

func (c *Consumer) listenSequential(ctx context.Context) error {
	backoff := backoffMin

	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				slog.InfoContext(ctx, "kafka consumer stopped")
				return nil //nolint:nilerr
			}
			slog.ErrorContext(ctx, "fetch message error", "err", err, "retryIn", backoff)
			time.Sleep(backoff)
			backoff *= 2
			if backoff > backoffMax {
				backoff = backoffMax
			}
			continue
		}

		backoff = backoffMin

		c.processAndCommit(ctx, msg)
	}
}

func (c *Consumer) listenParallel(ctx context.Context) error {
	backoff := backoffMin
	sem := make(chan struct{}, c.workers)
	var wg sync.WaitGroup
	tracker := newOffsetTracker()

	// фоновый коммит по watermark
	commitDone := make(chan struct{})
	go func() {
		defer close(commitDone)
		c.commitLoop(ctx, tracker)
	}()

	defer func() {
		wg.Wait()       // дождаться все горутины
		tracker.close() // остановить commit loop
		<-commitDone    // дождаться финальный коммит
	}()

	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				slog.InfoContext(ctx, "kafka consumer stopped")
				return nil
			}
			slog.ErrorContext(ctx, "fetch message error", "err", err, "retryIn", backoff)
			time.Sleep(backoff)
			backoff *= 2
			if backoff > backoffMax {
				backoff = backoffMax
			}
			continue
		}

		backoff = backoffMin
		tracker.track(msg)

		sem <- struct{}{}
		wg.Add(1)
		go func(m kafka.Message) {
			defer func() { <-sem; wg.Done() }()
			c.processRoute(ctx, m)
			tracker.markDone(m)
		}(msg)
	}
}

// commitLoop периодически коммитит watermark
func (c *Consumer) commitLoop(ctx context.Context, tracker *offsetTracker) {
	ticker := time.NewTicker(commitTickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.commitWatermark(ctx, tracker)
		case <-tracker.closeCh:
			// финальный коммит при shutdown
			c.commitWatermark(context.Background(), tracker) //nolint:contextcheck
			return
		}
	}
}

func (c *Consumer) commitWatermark(ctx context.Context, tracker *offsetTracker) {
	msgs := tracker.watermark()
	for _, msg := range msgs {
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			slog.ErrorContext(ctx, "commit message error", "err", err)
		}
	}
}

// processAndCommit обработка + коммит для последовательного режима
func (c *Consumer) processAndCommit(ctx context.Context, msg kafka.Message) {
	switch c.commitStrategy {
	case AtMostOnce:
		c.commit(ctx, msg)
		if err := c.route(ctx, msg); err != nil {
			slog.ErrorContext(ctx, "handle message error", "err", err)
		}

	case AtLeastOnce:
		c.processRoute(ctx, msg)
		c.commit(ctx, msg)
	}
}

// processRoute обработка с retry логикой
func (c *Consumer) processRoute(ctx context.Context, msg kafka.Message) {
	routeErr := c.route(ctx, msg)
	if routeErr == nil {
		return
	}

	if c.commitStrategy == AtMostOnce {
		slog.ErrorContext(ctx, "handle message error", "err", routeErr)
		return
	}

	for attempt := 1; attempt <= c.maxRetries; attempt++ {
		slog.WarnContext(ctx, "retry handler", "attempt", attempt, "maxRetries", c.maxRetries)
		time.Sleep(c.retryInterval)
		routeErr = c.route(ctx, msg)
		if routeErr == nil {
			return
		}
	}

	slog.ErrorContext(ctx, "handler failed after retries", "err", routeErr)
}

func (c *Consumer) commit(ctx context.Context, msg kafka.Message) {
	if err := c.reader.CommitMessages(ctx, msg); err != nil {
		slog.ErrorContext(ctx, "commit message error", "err", err)
	}
}

// Close закрывает соединение с Kafka
func (c *Consumer) Close(_ context.Context) error {
	return c.reader.Close()
}

func (c *Consumer) route(ctx context.Context, msg kafka.Message) (err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "panic recovered in kafka handler", "error", r)
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	key := strings.ToUpper(c.resolver(msg))

	// сначала точный match — O(1)
	if handler, ok := c.exactHandlers[key]; ok {
		return handler(ctx, msg)
	}

	// затем prefix match
	for _, ph := range c.prefixHandlers {
		if strings.HasPrefix(key, ph.match) {
			return ph.handler(ctx, msg)
		}
	}

	// затем suffix match
	for _, sh := range c.suffixHandlers {
		if strings.HasSuffix(key, sh.match) {
			return sh.handler(ctx, msg)
		}
	}

	// затем func match
	for _, fh := range c.funcHandlers {
		if fh.fn(key) {
			return fh.handler(ctx, msg)
		}
	}

	return nil
}
