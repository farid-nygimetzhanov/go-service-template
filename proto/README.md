# proto/

Файлы Protocol Buffers для gRPC сервисов.

## Структура

```
proto/
  blog/v1/
    blog.proto       -- описание gRPC сервиса блога
```

Формат пути: `<сервис>/v1/<сервис>.proto`. Версия `v1` позволяет в будущем создать `v2` без поломки.

## Генерация Go кода

```bash
make proto-generate
```

Сгенерированный код попадает в `gen/proto/blog/v1/`:
- `blog.pb.go` -- структуры сообщений
- `blog_grpc.pb.go` -- интерфейсы клиента и сервера

## Зависимости для генерации

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Также нужен `protoc` (Protocol Buffers compiler).

## Пример proto файла

```protobuf
syntax = "proto3";

package blog.v1;

option go_package = "go-service-template/gen/proto/blog/v1;blogv1";

service BlogService {
  rpc GetPost(GetPostRequest) returns (GetPostResponse);
  rpc ListPosts(ListPostsRequest) returns (ListPostsResponse);
}

message GetPostRequest {
  int64 id = 1;
}

message GetPostResponse {
  int64 id = 1;
  string title = 2;
  string content = 3;
}
```

## Использование

После генерации реализовать интерфейс `BlogServiceServer` в `internal/transport/grpc/handlers/` и зарегистрировать в `server.go`.
