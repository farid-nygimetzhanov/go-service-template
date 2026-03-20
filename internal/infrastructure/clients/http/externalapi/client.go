package externalapi

import "go-service-template/pkg/httpclientwrapper"

// userResponse структура ответа внешнего REST API
type userResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Client REST-клиент для внешнего API через httpclientwrapper
type Client struct {
	httpClient *httpclientwrapper.HttpClient
	baseURL    string
}

// NewClient создаёт REST-клиент с предварительно инициализированным httpclientwrapper
func NewClient(httpClient *httpclientwrapper.HttpClient, baseURL string) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}
