package httpclientwrapper

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"sync"
)

var (
	once            sync.Once
	httpCli         *http.Client
	httpCliInsecure *http.Client
)

// NewMainHttpClient инициализирует http клиенты.
func NewMainHttpClient(
	cfg ConfigHttpClient,
	persistentBeforeHooks []HookFunc,
	persistentAfterHooks []HookFunc,
) *HttpClient {
	once.Do(func() {
		c := cfg.withDefaults()

		dialer := &net.Dialer{
			Timeout:   c.DialTimeout,
			KeepAlive: c.KeepAlive,
		}

		var proxyFunc func(*http.Request) (*url.URL, error)
		switch {
		case c.ProxyURL != "":
			proxyURL, err := url.Parse(c.ProxyURL)
			if err == nil {
				proxyFunc = http.ProxyURL(proxyURL)
			}
		case c.EnableProxyFromEnvironment:
			proxyFunc = http.ProxyFromEnvironment
		}

		httpCli = &http.Client{
			Timeout: c.Timeout,
			Transport: &http.Transport{
				Proxy:               proxyFunc,
				DialContext:         dialer.DialContext,
				TLSHandshakeTimeout: c.TLSHandshakeTimeout,
				MaxIdleConns:        c.MaxIdleConns,
				MaxIdleConnsPerHost: c.MaxIdleConnsPerHost,
				MaxConnsPerHost:     c.MaxConnsPerHost,
				IdleConnTimeout:     c.IdleConnTimeout,
				ForceAttemptHTTP2:   true,
			},
		}

		httpCliInsecure = &http.Client{
			Timeout: c.Timeout,
			Transport: &http.Transport{
				Proxy:               proxyFunc,
				DialContext:         dialer.DialContext,
				TLSHandshakeTimeout: c.TLSHandshakeTimeout,
				MaxIdleConns:        c.MaxIdleConns,
				MaxIdleConnsPerHost: c.MaxIdleConnsPerHost,
				MaxConnsPerHost:     c.MaxConnsPerHost,
				IdleConnTimeout:     c.IdleConnTimeout,
				ForceAttemptHTTP2:   true,
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true, // #nosec G402
				},
			},
		}
	})

	return &HttpClient{
		clientContext: &HttpClientContext{
			RequestHeaders:     make(map[string]string),
			RequestQueryParams: make(map[string]string),
		},
		beforeHooks: persistentBeforeHooks,
		afterHooks:  persistentAfterHooks,
	}
}
