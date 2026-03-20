# internal/

Основной код приложения. Пакеты из `internal/` недоступны извне модуля (ограничение Go).

## Слои Clean Architecture

```
transport  ->  service  ->  domain  <-  infrastructure
(вход)      (логика)    (ядро)      (адаптеры)
```

### domain/
Ядро приложения. Сущности (`entity.go`), интерфейсы (`repository_interface.go`, `service_interface.go`). Не зависит ни от одного другого слоя.

### service/
Бизнес-логика. Реализует `ServiceInterface` из domain. Зависит только от интерфейсов domain. Ошибки оборачивает через `fmt.Errorf("%w", err)`.

### infrastructure/
Адаптеры к внешнему миру: БД, gRPC/REST клиенты. Реализует `RepositoryInterface` из domain. Ошибки оборачивает через `errlib`.

### transport/
Точки входа: HTTP хендлеры, gRPC хендлеры, Kafka обработчики. Вызывает service. Ошибки оборачивает через `errlib`.

## Правила зависимостей

- domain не импортирует ничего из internal
- service импортирует только domain
- infrastructure импортирует domain (для интерфейсов и сущностей)
- transport импортирует domain (для интерфейсов) и pkg (для errlib, httpserverwrapper)
- Интерфейсы определяются на стороне потребителя (в domain)
- DI через конструкторы, никаких глобальных переменных
