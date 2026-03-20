.PHONY: build run test lint swagger proto

LOCAL_BIN := $(CURDIR)/bin

GOLANGCI_LINT := $(LOCAL_BIN)/golangci-lint
SWAG := $(LOCAL_BIN)/swag
PROTOC_GEN_GO := $(LOCAL_BIN)/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(LOCAL_BIN)/protoc-gen-go-grpc

GOLANGCI_LINT_VERSION := v2.11.3
SWAG_VERSION := v1.16.6
PROTOC_GEN_GO_VERSION := v1.36.11
PROTOC_GEN_GO_GRPC_VERSION := v1.5.1

build:
	go build -o $(LOCAL_BIN)/blog-service ./cmd/blog/main.go

run:
	go run ./cmd/blog/main.go

test:
	go test -race ./... -v -count=1

lint: .install-lint
	$(GOLANGCI_LINT) run ./... --color always

swagger: .install-swag
	$(SWAG) init -g internal/transport/http/handlers/swagger.go -o docs --parseDependency --parseInternal

proto: .install-protoc-gen
	@find proto -name "*.proto" -print0 | xargs -0 -I{} protoc \
		--proto_path=proto \
		--plugin=protoc-gen-go=$(PROTOC_GEN_GO) \
		--plugin=protoc-gen-go-grpc=$(PROTOC_GEN_GO_GRPC) \
		--go_out=gen --go_opt=paths=source_relative \
		--go-grpc_out=gen --go-grpc_opt=paths=source_relative \
		{}

.install-lint:
	@test -f $(GOLANGCI_LINT) || (echo "Installing golangci-lint $(GOLANGCI_LINT_VERSION)..." && \
		GOBIN=$(LOCAL_BIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION))

.install-swag:
	@test -f $(SWAG) || (echo "Installing swag $(SWAG_VERSION)..." && \
		GOBIN=$(LOCAL_BIN) go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION))

.install-protoc-gen:
	@test -f $(PROTOC_GEN_GO) || (echo "Installing protoc-gen-go $(PROTOC_GEN_GO_VERSION)..." && \
		GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION))
	@test -f $(PROTOC_GEN_GO_GRPC) || (echo "Installing protoc-gen-go-grpc $(PROTOC_GEN_GO_GRPC_VERSION)..." && \
		GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION))
