# config/

Конфигурация приложения. Загружается один раз как singleton через `config.Get()`.

## Как работает

Пакет `cfgutil` загружает значения из `.env` файла и переменных окружения через viper. Приоритет: переменные окружения > `.env` файл > тег `default`.

## Теги

- `env:"APP.SERVER.PORT"` -- имя переменной окружения
- `default:"8080"` -- значение по умолчанию
- `validate:"optional"` -- поле не обязательно (без этого тега cfgutil вернёт ошибку если значение не найдено)

## Пример добавления нового параметра

```go
type Config struct {
    // ...
    Redis struct {
        Host string `env:"APP.REDIS.HOST" default:"localhost"`
        Port uint   `env:"APP.REDIS.PORT" default:"6379"`
    }
}
```

В `.env`:
```
APP.REDIS.HOST=redis-cluster
APP.REDIS.PORT=6379
```

## Поддерживаемые типы

- `string`, `int`, `uint`, `bool`
- `time.Duration` (формат: `5s`, `10m`, `1h`)
- `[]string` (через запятую: `broker1:9092,broker2:9092`)
- `map` (JSON строка)

## Использование

```go
cfg := config.Get()
fmt.Println(cfg.Server.Port)
fmt.Println(cfg.IsLocal())
```
