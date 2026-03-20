# clients/

Клиенты для обращения к внешним сервисам.

## Структура

```
clients/
  grpc/userclient/     -- gRPC клиент
    client.go          -- подключение, структура, Close()
    get_user.go        -- метод GetUser
  http/externalapi/    -- REST клиент
    client.go          -- структура, конструктор
    get_user.go        -- метод GetUser
```

## gRPC клиент

```go
type Client struct {
    conn *grpc.ClientConn
}

func NewClient(addr string) (*Client, error) {
    conn, err := grpc.NewClient(addr,
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        return nil, fmt.Errorf("userclient.NewClient: %w", err)
    }

    return &Client{conn: conn}, nil
}

func (c *Client) Close() error {
    return c.conn.Close()
}
```

Не забыть зарегистрировать `Close()` через `gracefully.MustClose` в `run.go`.

## REST клиент

Использует `httpclientwrapper` для HTTP запросов:

```go
type Client struct {
    httpClient *httpclientwrapper.HttpClient
    baseURL    string
}

func NewClient(baseURL string, httpClient *httpclientwrapper.HttpClient) *Client {
    return &Client{httpClient: httpClient, baseURL: baseURL}
}
```

## Добавление нового клиента

1. Создать директорию `clients/grpc/<name>/` или `clients/http/<name>/`
2. В `client.go` -- структура, конструктор, `Close()`
3. Каждый метод API в отдельном файле
4. Подключить в `run.go`, зарегистрировать закрытие
