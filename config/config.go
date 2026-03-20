package config

import (
	"time"
)

type Config struct {
	Environment           string `env:"APP.ENVIRONMENT" default:"local"`
	ServiceName           string `env:"APP.SERVICE_NAME" default:"blog-service"`
	LogLevel              string `env:"APP.LOG_LEVEL" default:"debug"`
	HttpServer            HttpServerConfig
	GrpcServer            GrpcServerConfig
	DB                    DBConfig
	Kafka                 KafkaConfig
	HttpClient            HttpClientConfig
	UserServiceHttpClient UserServiceHttpClient
	UserServiceGrpcClient UserServiceGrpcClient
	Pyroscope             PyroscopeConfig
}

type HttpServerConfig struct {
	Port uint `env:"APP.SERVER.PORT" default:"8080"`
}

type GrpcServerConfig struct {
	Port              uint          `env:"APP.GRPC_SERVER.PORT" default:"9090"`
	MaxConnectionIdle time.Duration `env:"APP.GRPC_SERVER.MAX_CONNECTION_IDLE" default:"5m"`
	MaxConnectionAge  time.Duration `env:"APP.GRPC_SERVER.MAX_CONNECTION_AGE" default:"30m"`
	KeepaliveTime     time.Duration `env:"APP.GRPC_SERVER.KEEPALIVE_TIME" default:"1m"`
	KeepaliveTimeout  time.Duration `env:"APP.GRPC_SERVER.KEEPALIVE_TIMEOUT" default:"20s"`
	MaxRecvMsgSize    int           `env:"APP.GRPC_SERVER.MAX_RECV_MSG_SIZE" default:"4194304"`
	MaxSendMsgSize    int           `env:"APP.GRPC_SERVER.MAX_SEND_MSG_SIZE" default:"4194304"`
}

type DBConfig struct {
	Host            string        `env:"APP.DB.HOST" default:"localhost"`
	Port            string        `env:"APP.DB.PORT" default:"5432"`
	User            string        `env:"APP.DB.USER" default:"postgres"`
	Password        string        `env:"APP.DB.PASSWORD" default:"postgres"`
	Name            string        `env:"APP.DB.NAME" default:"blog"`
	MaxOpenConns    int           `env:"APP.DB.MAX_OPEN_CONNS" default:"25"`
	MaxIdleConns    int           `env:"APP.DB.MAX_IDLE_CONNS" default:"10"`
	ConnMaxLifetime time.Duration `env:"APP.DB.CONN_MAX_LIFETIME" default:"5m"`
}

type KafkaConfig struct {
	Brokers        []string      `env:"APP.KAFKA.BROKERS" default:"localhost:9092"`
	Topic          string        `env:"APP.KAFKA.TOPIC" default:"blog-events"`
	GroupID        string        `env:"APP.KAFKA.GROUP_ID" default:"blog-service"`
	MinBytes       int           `env:"APP.KAFKA.MIN_BYTES" default:"1"`
	MaxBytes       int           `env:"APP.KAFKA.MAX_BYTES" default:"10485760"`
	MaxWait        time.Duration `env:"APP.KAFKA.MAX_WAIT" default:"3s"`
	CommitInterval time.Duration `env:"APP.KAFKA.COMMIT_INTERVAL" default:"1s"`
}

type HttpClientConfig struct {
	Timeout             time.Duration `env:"APP.HTTP_CLIENT.TIMEOUT" default:"30s"`
	KeepAlive           time.Duration `env:"APP.HTTP_CLIENT.KEEP_ALIVE" default:"30s"`
	MaxIdleConns        int           `env:"APP.HTTP_CLIENT.MAX_IDLE_CONNS" default:"100"`
	MaxIdleConnsPerHost int           `env:"APP.HTTP_CLIENT.MAX_IDLE_CONNS_PER_HOST" default:"100"`
	MaxConnsPerHost     int           `env:"APP.HTTP_CLIENT.MAX_CONNS_PER_HOST" default:"100"`
	IdleConnTimeout     time.Duration `env:"APP.HTTP_CLIENT.IDLE_CONN_TIMEOUT" default:"90s"`
}

type UserServiceHttpClient struct {
	Host    string        `env:"APP.USER_SERVICE_HTTP_CLIENT.HOST" default:"http://localhost:8081"`
	Secret  string        `env:"APP.USER_SERVICE_HTTP_CLIENT.SECRET" validate:"optional"`
	Timeout time.Duration `env:"APP.USER_SERVICE_HTTP_CLIENT.TIMEOUT" default:"30s"`
}

type UserServiceGrpcClient struct {
	Host string `env:"APP.USER_SERVICE_GRPC_CLIENT.HOST" default:"localhost:9091"`
}

type PyroscopeConfig struct {
	Enabled           bool   `env:"APP.PYROSCOPE.ENABLED" validate:"optional"`
	ServerAddress     string `env:"APP.PYROSCOPE.SERVER_ADDRESS" validate:"optional"`
	BasicAuthUser     string `env:"APP.PYROSCOPE.BASIC_AUTH_USER" validate:"optional"`
	BasicAuthPassword string `env:"APP.PYROSCOPE.BASIC_AUTH_PASSWORD" validate:"optional"`
	ProfileCPU        bool   `env:"APP.PYROSCOPE.PROFILE_CPU" validate:"optional"`
	ProfileHeap       bool   `env:"APP.PYROSCOPE.PROFILE_HEAP" validate:"optional"`
	ProfileGoroutine  bool   `env:"APP.PYROSCOPE.PROFILE_GOROUTINE" validate:"optional"`
	ProfileMutex      bool   `env:"APP.PYROSCOPE.PROFILE_MUTEX" validate:"optional"`
	ProfileBlock      bool   `env:"APP.PYROSCOPE.PROFILE_BLOCK" validate:"optional"`
}

func (c *Config) IsLocal() bool {
	return c.Environment == "local"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}
