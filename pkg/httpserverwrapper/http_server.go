package httpserverwrapper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"go-service-template/pkg/colorutil"
	"go-service-template/pkg/errlib"
)

type JsonResponse struct {
	Data  interface{}      `json:"data,omitempty"`
	Error *errlib.AppError `json:"error,omitempty"`
}

type Server struct {
	port       string
	httpServer *http.Server
	router     *ServerRouter
}

// ServerOption — функция для переопределения настроек http.Server.
type ServerOption func(*http.Server)

// WithMaxHeaderBytes переопределяет максимальный размер заголовков HTTP-запроса.
func WithMaxHeaderBytes(bytes int) ServerOption {
	return func(s *http.Server) {
		s.MaxHeaderBytes = bytes
	}
}

// WithReadTimeout переопределяет тайм-аут на чтение запроса.
func WithReadTimeout(d time.Duration) ServerOption {
	return func(s *http.Server) {
		s.ReadTimeout = d
	}
}

// WithWriteTimeout переопределяет тайм-аут на запись ответа.
func WithWriteTimeout(d time.Duration) ServerOption {
	return func(s *http.Server) {
		s.WriteTimeout = d
	}
}

// WithIdleTimeout переопределяет таймаут ожидания между keep-alive запросами.
func WithIdleTimeout(d time.Duration) ServerOption {
	return func(s *http.Server) {
		s.IdleTimeout = d
	}
}

func NewServer(port uint, opts ...ServerOption) *Server {
	portStr := strconv.Itoa(int(port)) //nolint:gosec

	httpServer := &http.Server{
		Addr:              fmt.Sprintf("%s:%s", "0.0.0.0", portStr),
		MaxHeaderBytes:    16 * 1024 * 1024,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	for _, opt := range opts {
		opt(httpServer)
	}

	s := &Server{
		router:     NewServerRouter(chi.NewRouter()),
		port:       portStr,
		httpServer: httpServer,
	}

	return s
}

func (s *Server) SetReadTimeout(timeout time.Duration) {
	s.httpServer.ReadTimeout = timeout
}

func (s *Server) SetWriteTimeout(timeout time.Duration) {
	s.httpServer.WriteTimeout = timeout
}

func (s *Server) SetIdleTimeout(timeout time.Duration) {
	s.httpServer.IdleTimeout = timeout
}

func (s *Server) SetMaxHeaderBytes(maxHeaderBytes int) {
	s.httpServer.MaxHeaderBytes = maxHeaderBytes
}

func (s *Server) SetupMiddlewares(middlewares ...func(next http.Handler) http.Handler) {
	for _, middleware := range middlewares {
		s.router.Use(middleware)
	}
}

func (s *Server) Start() error {
	fmt.Println(colorutil.Purple("HTTP Server listen on port ", s.port, " ..."))
	return s.httpServer.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) SetupRoutes(setup func(router *ServerRouter)) {
	setup(s.router)

	s.httpServer.Handler = s.router
}

// HandlerFunc определяет сигнатуру для обработчика с Context
type HandlerFunc func(c *Context) error

type ServerRouter struct {
	router chi.Router
}

func NewServerRouter(router chi.Router) *ServerRouter {
	return &ServerRouter{router: router}
}

func (s *ServerRouter) wrapHandler(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Создаем контекст для handler
		c := NewContext(w, r)

		// Вызываем handler
		if err := h(c); err != nil {
			// Если handler вернул ошибку - обрабатываем её
			s.RespondError(r, w, err)
			return
		}

		// Если handler не отправил ответ - это ошибка
		if !c.Responded() {
			slog.ErrorContext(r.Context(), "handler did not send response")
		}
	}
}

func (s *ServerRouter) Group(pattern string, fn func(s *ServerRouter), middlewares ...func(http.Handler) http.Handler) {
	s.router.Route(pattern, func(cr chi.Router) {
		if len(middlewares) > 0 {
			cr.Use(middlewares...)
		}
		s := NewServerRouter(cr)
		fn(s)
	})
}

func (s *ServerRouter) Use(middlewares ...func(http.Handler) http.Handler) {
	s.router.Use(middlewares...)
}

func (s *ServerRouter) Get(pattern string, h HandlerFunc, middlewares ...func(http.Handler) http.Handler) {
	handler := s.wrapHandler(h)
	if len(middlewares) > 0 {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler).ServeHTTP
		}
	}
	s.router.Get(pattern, handler)
}

func (s *ServerRouter) Post(pattern string, h HandlerFunc, middlewares ...func(http.Handler) http.Handler) {
	handler := s.wrapHandler(h)
	if len(middlewares) > 0 {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler).ServeHTTP
		}
	}
	s.router.Post(pattern, handler)
}

func (s *ServerRouter) Put(pattern string, h HandlerFunc, middlewares ...func(http.Handler) http.Handler) {
	handler := s.wrapHandler(h)
	if len(middlewares) > 0 {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler).ServeHTTP
		}
	}
	s.router.Put(pattern, handler)
}

func (s *ServerRouter) Delete(pattern string, h HandlerFunc, middlewares ...func(http.Handler) http.Handler) {
	handler := s.wrapHandler(h)
	if len(middlewares) > 0 {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler).ServeHTTP
		}
	}
	s.router.Delete(pattern, handler)
}

func (s *ServerRouter) Patch(pattern string, h HandlerFunc, middlewares ...func(http.Handler) http.Handler) {
	handler := s.wrapHandler(h)
	if len(middlewares) > 0 {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler).ServeHTTP
		}
	}
	s.router.Patch(pattern, handler)
}

func (s *ServerRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	s.router.ServeHTTP(w, req)
}

// RespondError - отправляет ошибку в RESTFULL формате
// todo добавить локализацию
func (s *ServerRouter) RespondError(_ *http.Request, w http.ResponseWriter, err error) {
	// Конвертируем err в AppError
	errResult := s.mapError(err)
	if errResult.HttpStatusCode == 0 {
		errResult.HttpStatusCode = http.StatusInternalServerError
	}

	// Отправить JSON
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(errResult.HttpStatusCode)
	_ = json.NewEncoder(w).Encode(errResult)
}

func (s *ServerRouter) mapError(err error) *errlib.AppError {
	var errResult *errlib.AppError

	// Если уже наш тип - используем как есть
	if errors.As(err, &errResult) {
		return errResult
	}

	// Проверяем dbp error с методом GetHttpStatusCode
	type httpStatusCoder interface {
		GetHttpStatusCode() int
	}

	var statusErr httpStatusCoder
	if !errors.As(err, &statusErr) {
		return errlib.NewInternalError(err)
	}

	// Маппинг статус-кода в конструктор
	statusCode := statusErr.GetHttpStatusCode()
	switch statusCode {
	case 400:
		return errlib.NewValidationError(nil, err)
	case 401:
		return errlib.NewUnauthorizedError(err)
	case 403:
		return errlib.NewForbiddenError(err)
	default:
		return errlib.NewInternalError(err)
	}
}

// ============================================================================
// Context - для Handler
// ============================================================================

// Context представляет контекст HTTP запроса с удобными методами для работы
type Context struct {
	Request        *http.Request
	ResponseWriter http.ResponseWriter
	responded      bool // Флаг - что ответ уже отправлен
}

// NewContext создает новый контекст запроса
func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Request:        r,
		ResponseWriter: w,
		responded:      false,
	}
}

// Context возвращает context. Context из запроса
func (c *Context) Context() context.Context {
	return c.Request.Context()
}

// ============================================================================
// Response методы
// ============================================================================

// JSON отправляет JSON ответ
func (c *Context) JSON(status int, data interface{}) error {
	if c.responded {
		return errors.New("response already sent")
	}

	c.ResponseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.ResponseWriter.WriteHeader(status)
	c.responded = true

	if err := json.NewEncoder(c.ResponseWriter).Encode(JsonResponse{Data: data}); err != nil {
		return fmt.Errorf("failed to encode json: %w", err)
	}

	return nil
}

// JSONRaw отправляет JSON ответ в чистом виде
func (c *Context) JSONRaw(status int, data interface{}) error {
	if c.responded {
		return errors.New("response already sent")
	}
	c.ResponseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.ResponseWriter.WriteHeader(status)
	c.responded = true
	if err := json.NewEncoder(c.ResponseWriter).Encode(data); err != nil {
		return fmt.Errorf("failed to encode json: %w", err)
	}
	return nil
}

// File отправляет файл клиенту как скачиваемый attachment.
// Используй когда источник данных — готовый io.Reader (файл, http.Response.Body, буфер).
//
// Заголовки:
//   - Content-Type: переданный contentType (определяет иконку, приложение для открытия)
//   - Content-Disposition: attachment; filename="..." (браузер скачает, а не откроет)
//
// Пример:
//
//	file, _ := os.Open("report.pdf")
//	defer file.Close()
//	return c.File(file, "report.pdf", "application/pdf")
func (c *Context) File(reader io.Reader, filename, contentType string) error {
	return c.Stream(filename, contentType, func(w io.Writer) error {
		_, err := io.Copy(w, reader)
		return err
	})
}

// Stream отправляет потоковые данные клиенту как скачиваемый файл.
// Используй когда нужно писать данные в io.Writer (генерация на лету, проксирование, base64 декодирование).
//
// Заголовки:
//   - Content-Type: переданный contentType (определяет иконку, приложение для открытия)
//   - Content-Disposition: attachment; filename="..." (браузер скачает, а не откроет)
//
// Пример — проксирование из внешнего API:
//
//	return c.Stream("report.pdf", "application/pdf", func(w io.Writer) error {
//	    return service.DownloadTo(ctx, docID, w)
//	})
//
// Пример — генерация CSV на лету:
//
//	return c.Stream("export.csv", "text/csv", func(w io.Writer) error {
//	    writer := csv.NewWriter(w)
//	    for _, row := range data {
//	        writer.Write(row)
//	    }
//	    writer.Flush()
//	    return writer.Error()
//	})
func (c *Context) Stream(filename, contentType string, fn func(w io.Writer) error) error {
	if c.responded {
		return errors.New("response already sent")
	}

	c.ResponseWriter.Header().Set("Content-Type", contentType)
	c.ResponseWriter.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(
			`attachment; filename="%s"; filename*=UTF-8''%s`,
			sanitizeASCIIFilename(filename),
			url.PathEscape(filename),
		),
	)
	// responded = true до fn(), потому что после первой записи
	// заголовки уже отправлены и откатить ответ невозможно
	c.responded = true

	if err := fn(c.ResponseWriter); err != nil {
		return fmt.Errorf("stream error: %w", err)
	}

	return nil
}

// sanitizeASCIIFilename возвращает безопасное ASCII имя файла для
// fallback-поля filename="..." в Content-Disposition.
// Не-ASCII символы заменяются на '_'.
func sanitizeASCIIFilename(filename string) string {
	result := make([]byte, 0, len(filename))
	for _, r := range filename {
		if r > 127 || r == '"' || r == '\\' {
			result = append(result, '_')
		} else {
			result = append(result, byte(r)) //nolint:gosec
		}
	}
	return string(result)
}

// NoContent отправляет пустой ответ с кодом 204
func (c *Context) NoContent() error {
	if c.responded {
		return errors.New("response already sent")
	}

	c.ResponseWriter.WriteHeader(http.StatusNoContent)
	c.responded = true
	return nil
}

// Status устанавливает HTTP статус код
func (c *Context) Status(code int) *Context {
	c.ResponseWriter.WriteHeader(code)
	return c
}

// ============================================================================
// Request методы для чтения данных
// ============================================================================

// Query возвращает значение query параметра
func (c *Context) Query(key string) string {
	return c.Request.URL.Query().Get(key)
}

// QueryDefault возвращает значение query параметра или defaultValue
func (c *Context) QueryDefault(key, defaultValue string) string {
	if value := c.Request.URL.Query().Get(key); value != "" {
		return value
	}
	return defaultValue
}

// QueryInt возвращает query параметр как int
func (c *Context) QueryInt(key string) (int, error) {
	value := c.Request.URL.Query().Get(key)
	if value == "" {
		return 0, fmt.Errorf("query param '%s' not found", key)
	}
	return strconv.Atoi(value)
}

// QueryIntDefault возвращает query параметр как int или defaultValue
func (c *Context) QueryIntDefault(key string, defaultValue int) int {
	value := c.Request.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	intVal, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intVal
}

// Param возвращает значение URL path параметра (из chi router)
func (c *Context) Param(key string) string {
	return chi.URLParam(c.Request, key)
}

// Header возвращает значение заголовка
func (c *Context) Header(key string) string {
	return c.Request.Header.Get(key)
}

// Responded возвращает true, если ответ уже был отправлен
func (c *Context) Responded() bool {
	return c.responded
}

// MarkResponded выставляет флаг responded = true.
// Используется когда ответ пишется напрямую в ResponseWriter, минуя методы Context (JSON, JSONRaw и т.д.),
// например в SwaggerHandler.
func (c *Context) MarkResponded() {
	c.responded = true
}
