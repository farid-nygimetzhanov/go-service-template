package boot

import (
	"go-service-template/cmd/blog/boot/httphooks"
	"go-service-template/config"
	"go-service-template/pkg/httpclientwrapper"
)

// InitHttpClient создаёт общий HTTP клиент с хуками логирования
func InitHttpClient(cfg config.HttpClientConfig) *httpclientwrapper.HttpClient {
	return httpclientwrapper.NewMainHttpClient(
		httpclientwrapper.ConfigHttpClient{
			Timeout:             cfg.Timeout,
			KeepAlive:           cfg.KeepAlive,
			MaxIdleConns:        cfg.MaxIdleConns,
			MaxIdleConnsPerHost: cfg.MaxIdleConnsPerHost,
			MaxConnsPerHost:     cfg.MaxConnsPerHost,
			IdleConnTimeout:     cfg.IdleConnTimeout,
		},
		[]httpclientwrapper.HookFunc{
			httphooks.TracerBeforeHook,
			httphooks.LoggerBeforeHook,
		},
		[]httpclientwrapper.HookFunc{
			httphooks.LoggerAfterHook,
			httphooks.TracerAfterHook,
		},
	)
}
