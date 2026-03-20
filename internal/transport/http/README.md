# transport/http/

HTTP сервер на основе `httpserverwrapper` (обёртка над chi router).

## Структура

```
http/
  routes.go          -- регистрация всех маршрутов
  handlers/
    base.go          -- health check эндпоинты
    posts.go         -- хендлеры постов
    comments.go      -- хендлеры комментариев
    pages.go         -- хендлеры страниц
  middlewares/
    recovery.go      -- перехват паник
    request_id.go    -- генерация/прокидывание request_id
    logger.go        -- логирование запросов
```

## httpserverwrapper.Context

Хендлеры принимают `*httpserverwrapper.Context` вместо стандартных `w, r`:

```go
func (h *PostsHandler) GetByID(c *httpserverwrapper.Context) error {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return errlib.NewBadRequestError("некорректный ID", err)
    }

    post, err := h.service.GetByID(c.Context(), id)
    if err != nil {
        return err
    }

    return c.JSON(http.StatusOK, post)
}
```

Основные методы Context:
- `c.JSON(status, data)` -- JSON ответ, оборачивает в `{data: ...}`
- `c.JSONRaw(status, data)` -- JSON без обёртки
- `c.NoContent()` -- 204 без тела
- `c.File(reader, filename, contentType)` -- скачивание файла
- `c.Stream(filename, contentType, fn)` -- потоковая отдача
- `c.Param("id")` -- path параметр
- `c.Query("key")` -- query параметр
- `c.QueryIntDefault("limit", 20)` -- query с дефолтом
- `c.Context()` -- `context.Context` из запроса
- `c.Header("key")` -- заголовок запроса

## routes.go

Регистрация маршрутов через `ServerRouter`:

```go
func (rt *Routes) Setup(router *httpserverwrapper.ServerRouter) {
    router.Get("/health/live", handlers.HealthLive)

    router.Group("/api/v1", func(r *httpserverwrapper.ServerRouter) {
        r.Group("/posts", func(r *httpserverwrapper.ServerRouter) {
            r.Get("/", rt.postsHandler.List)
            r.Post("/", rt.postsHandler.Create)
            r.Get("/{id}", rt.postsHandler.GetByID)
        })
    })
}
```

## Обработка ошибок

Если хендлер возвращает ошибку, `httpserverwrapper` автоматически маппит её в JSON:
- `*errlib.AppError` -- используется как есть (HTTP код, сообщение)
- Любая другая ошибка -- маппится в 500 Internal Error

## Добавление нового хендлера

1. Создать файл в `handlers/` (например `orders.go`)
2. Структура с `ServiceInterface` + конструктор `NewOrdersHandler`
3. Зарегистрировать маршруты в `routes.go`
4. Подключить в `run.go`
