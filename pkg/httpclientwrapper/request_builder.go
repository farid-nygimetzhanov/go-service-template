package httpclientwrapper

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (c *HttpClient) Get(url string) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestURL = url
	newClient.clientContext.RequestMethod = http.MethodGet
	return newClient
}

func (c *HttpClient) Post(url string) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestURL = url
	newClient.clientContext.RequestMethod = http.MethodPost
	return newClient
}

func (c *HttpClient) Put(url string) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestURL = url
	newClient.clientContext.RequestMethod = http.MethodPut
	return newClient
}

func (c *HttpClient) Delete(url string) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestURL = url
	newClient.clientContext.RequestMethod = http.MethodDelete
	return newClient
}

func (c *HttpClient) WithHeaders(headers map[string]string) *HttpClient {
	newClient := c.clone()
	for k, v := range headers {
		newClient.clientContext.RequestHeaders[k] = v
	}
	return newClient
}

func (c *HttpClient) WithBodyJSON(body interface{}) *HttpClient {
	newClient := c.clone()
	newClient.payload = body
	newClient.bodyFormat = formatJSON
	return newClient
}

func (c *HttpClient) WithBodyXml(body interface{}) *HttpClient {
	newClient := c.clone()
	newClient.payload = body
	newClient.bodyFormat = formatXML
	return newClient
}

func (c *HttpClient) WithBodyFiles(files ...UploadFile) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestFiles = append(newClient.clientContext.RequestFiles, files...)
	return newClient
}

// WithFormData устанавливает данные для отправки как application/x-www-form-urlencoded.
func (c *HttpClient) WithFormData(data map[string]string) *HttpClient {
	newClient := c.clone()
	if newClient.formData == nil {
		newClient.formData = make(map[string]string)
	}
	for k, v := range data {
		newClient.formData[k] = v
	}
	return newClient
}

func (c *HttpClient) WithResponseJSON(response interface{}) *HttpClient {
	newClient := c.clone()
	newClient.responseTargets = append(newClient.responseTargets, responseTarget{
		value:  response,
		format: formatJSON,
	})
	return newClient
}

func (c *HttpClient) WithResponseXML(response interface{}) *HttpClient {
	newClient := c.clone()
	newClient.responseTargets = append(newClient.responseTargets, responseTarget{
		value:  response,
		format: formatXML,
	})
	return newClient
}

func (c *HttpClient) WithQueryParams(params map[string]string) *HttpClient {
	newClient := c.clone()
	for k, v := range params {
		newClient.clientContext.RequestQueryParams[k] = v
	}
	return newClient
}

func (c *HttpClient) WithTimeout(timeout time.Duration) *HttpClient {
	newClient := c.clone()
	newClient.timeout = timeout
	return newClient
}

func (c *HttpClient) WithFiles(files ...UploadFile) *HttpClient {
	newClient := c.clone()
	newClient.clientContext.RequestFiles = append(newClient.clientContext.RequestFiles, files...)
	return newClient
}

func (c *HttpClient) WithInsecureTLS(skip bool) *HttpClient {
	newClient := c.clone()
	newClient.insecureSkipVerify = skip
	return newClient
}

func (c *HttpClient) Before(hook HookFunc) *HttpClient {
	newClient := c.clone()
	newClient.beforeHooks = append(newClient.beforeHooks, hook)
	return newClient
}

func (c *HttpClient) After(hook HookFunc) *HttpClient {
	newClient := c.clone()
	newClient.afterHooks = append(newClient.afterHooks, hook)
	return newClient
}

func (c *HttpClient) Body() ([]byte, error) {
	if c.payload == nil {
		return nil, nil
	}
	body, err := json.Marshal(c.payload)
	if err != nil {
		err = fmt.Errorf("json marshal payload error: %w", err)
		c.errLog(context.Background(), fmt.Sprintf("Body(): failed to marshal payload %T to json", c.payload), err.Error())
		return nil, err
	}
	return body, nil
}

func (c *HttpClient) clone() *HttpClient {
	newClient := &HttpClient{
		payload: c.payload,
		clientContext: &HttpClientContext{
			RequestMethod:      c.clientContext.RequestMethod,
			RequestURL:         c.clientContext.RequestURL,
			RequestHeaders:     copyStringMap(c.clientContext.RequestHeaders),
			RequestQueryParams: copyStringMap(c.clientContext.RequestQueryParams),
			RequestStartTime:   time.Time{},
			RequestFiles:       append([]UploadFile(nil), c.clientContext.RequestFiles...),
		},
		responseTargets:    append([]responseTarget(nil), c.responseTargets...),
		formData:           copyStringMap(c.formData),
		timeout:            c.timeout,
		insecureSkipVerify: c.insecureSkipVerify,
		bodyFormat:         c.bodyFormat,
		beforeHooks:        append([]HookFunc(nil), c.beforeHooks...),
		afterHooks:         append([]HookFunc(nil), c.afterHooks...),
	}
	return newClient
}
