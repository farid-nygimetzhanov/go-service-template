package httpclientwrapper

import (
	"context"
	"io"
	"net/http"
	"time"
)

const (
	maxBodyErrorResp = 250

	formatJSON = "json"
	formatXML  = "xml"
)

// HookFunc — функция-хук для выполнения дополнительной логики.
type HookFunc func(ctx *HttpClientContext) error

// responseTarget — цель для десериализации ответа (json или xml).
type responseTarget struct {
	value  interface{}
	format string // "json" или "xml"
}

// HttpClient описывает HTTP клиент с возможностью настройки запроса.
type HttpClient struct {
	clientContext *HttpClientContext

	responseTargets    []responseTarget
	payload            interface{}
	formData           map[string]string
	insecureSkipVerify bool
	timeout            time.Duration
	timeoutSource      string
	bodyFormat         string

	beforeHooks []HookFunc
	afterHooks  []HookFunc
}

// HttpClientContext содержит информацию о запросе и ответе для логирования и хуков.
type HttpClientContext struct {
	context.Context

	RequestMethod      string
	RequestURL         string
	RequestHeaders     map[string]string
	RequestQueryParams map[string]string
	RequestBody        []byte
	RequestStartTime   time.Time
	RequestFiles       []UploadFile

	ResponseStatusCode int
	ResponseHeaders    map[string][]string
	ResponseBody       []byte
	ResponseError      error
}

func (c *HttpClientContext) Value(key interface{}) interface{} {
	return c.Context.Value(key)
}

func (c *HttpClientContext) Deadline() (deadline time.Time, ok bool) {
	return c.Context.Deadline()
}

func (c *HttpClientContext) Done() <-chan struct{} {
	return c.Context.Done()
}

func (c *HttpClientContext) Err() error {
	return c.Context.Err()
}

// UploadFile описывает файл для загрузки (upload).
type UploadFile struct {
	FieldName   string
	FileName    string
	Reader      io.Reader
	ContentType string
}

// ConfigHttpClient содержит настройки для http клиента.
// Все поля опциональны — если не заданы, используются значения по умолчанию.
type ConfigHttpClient struct {
	// Timeout — общий таймаут на весь запрос (включая соединение, отправку, ожидание ответа).
	// По умолчанию: 30s
	Timeout time.Duration

	// DialTimeout — таймаут на установку TCP соединения.
	// По умолчанию: 30s
	DialTimeout time.Duration

	// TLSHandshakeTimeout — таймаут на TLS handshake.
	// По умолчанию: 10s
	TLSHandshakeTimeout time.Duration

	// KeepAlive — интервал TCP keep-alive пакетов.
	// По умолчанию: 30s
	KeepAlive time.Duration

	// IdleConnTimeout — время жизни idle соединения в пуле.
	// По умолчанию: 90s
	IdleConnTimeout time.Duration

	// MaxIdleConns — максимальное количество idle соединений во всём пуле.
	// По умолчанию: 100
	MaxIdleConns int

	// MaxIdleConnsPerHost — максимальное количество idle соединений на один хост.
	// По умолчанию: 100
	MaxIdleConnsPerHost int

	// MaxConnsPerHost — максимальное количество соединений на один хост (включая active и idle).
	// По умолчанию: 100
	MaxConnsPerHost int

	// ProxyURL — URL прокси-сервера (например "http://proxy.corp:3128").
	// Если не задан, используется http.ProxyFromEnvironment (переменные HTTP_PROXY, HTTPS_PROXY).
	ProxyURL string

	// EnableProxyFromEnvironment — включает прокси из переменных окружения (HTTP_PROXY/HTTPS_PROXY).
	// По умолчанию прокси отключён (прямое соединение).
	// ProxyURL приоритетнее — если задан, используется он вместо переменных окружения.
	EnableProxyFromEnvironment bool
}

// Дефолтные значения для HTTP клиента (best practices).
const (
	defaultTimeout             = 30 * time.Second
	defaultDialTimeout         = 30 * time.Second
	defaultTLSHandshakeTimeout = 10 * time.Second
	defaultKeepAlive           = 30 * time.Second
	defaultIdleConnTimeout     = 90 * time.Second
	defaultMaxIdleConns        = 100
	defaultMaxIdleConnsPerHost = 100
	defaultMaxConnsPerHost     = 100
)

func (c *ConfigHttpClient) withDefaults() ConfigHttpClient {
	cfg := *c

	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = defaultDialTimeout
	}
	if cfg.TLSHandshakeTimeout == 0 {
		cfg.TLSHandshakeTimeout = defaultTLSHandshakeTimeout
	}
	if cfg.KeepAlive == 0 {
		cfg.KeepAlive = defaultKeepAlive
	}
	if cfg.IdleConnTimeout == 0 {
		cfg.IdleConnTimeout = defaultIdleConnTimeout
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = defaultMaxIdleConns
	}
	if cfg.MaxIdleConnsPerHost == 0 {
		cfg.MaxIdleConnsPerHost = defaultMaxIdleConnsPerHost
	}
	if cfg.MaxConnsPerHost == 0 {
		cfg.MaxConnsPerHost = defaultMaxConnsPerHost
	}

	return cfg
}

// DoResponse — унифицированный ответ для всех Do* методов.
type DoResponse struct {
	Status     string
	StatusCode int
	Headers    map[string][]string
	Body       []byte      // Заполняется при Do()
	Stream     *StreamBody // Заполняется при DoStream()
	Error      error       // Ошибка выполнения запроса

	httpResp *http.Response
}

// HasError проверяет наличие ошибки.
func (r *DoResponse) HasError() bool {
	return r.Error != nil
}

// IsSuccess проверяет успешный статус (2xx).
func (r *DoResponse) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// Close закрывает stream, если он есть.
func (r *DoResponse) Close() error {
	return r.Stream.Close()
}

// StreamBody содержит данные для потокового чтения ответа.
// ВАЖНО: вызывающая сторона ОБЯЗАНА вызвать Close() после использования!
type StreamBody struct {
	Reader      io.ReadCloser
	Size        int64 // Content-Length (-1 если неизвестен)
	ContentType string
	Filename    string // Извлечённое имя файла из Content-Disposition
}

// Close закрывает stream. Обязательно вызывать!
func (s *StreamBody) Close() error {
	if s != nil && s.Reader != nil {
		return s.Reader.Close()
	}
	return nil
}
