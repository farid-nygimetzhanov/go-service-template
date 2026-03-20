package httpclientwrapper

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"time"
)

func (c *HttpClient) determineTimeout(ctx context.Context, cli *http.Client) (time.Duration, string, error) {
	if c.timeout > 0 {
		return c.timeout, "provided", nil
	}

	if deadline, ok := ctx.Deadline(); ok {
		timeout := time.Until(deadline)
		if timeout > 0 {
			return timeout, "ctx.Deadline", nil
		}
	}

	if cli.Timeout > 0 {
		return cli.Timeout, "client.Timeout", nil
	}

	return 0, "", errors.New("timeout must be > 0")
}

// Do выполняет HTTP-запрос и загружает тело ответа в память.
// Используй для обычных API-запросов с небольшим телом ответа.
func (c *HttpClient) Do(ctx context.Context) DoResponse {
	doResp, err := c.doRequest(ctx)
	if err != nil {
		return DoResponse{Error: err}
	}
	defer func() {
		_ = doResp.httpResp.Body.Close()
	}()

	// Читаем тело в память
	body, err := io.ReadAll(doResp.httpResp.Body)
	if err != nil {
		c.errLog(ctx, "failed to read response body", err.Error())
		doResp.Error = c.buildError(err)
		return *doResp
	}

	doResp.Body = body
	c.clientContext.ResponseBody = body

	// Выполняем after-хуки
	c.runAfterHooks(ctx)

	// Parse JSON/XML если указано
	err = c.parseResponse(ctx, body, doResp.IsSuccess())
	if err != nil {
		doResp.Error = c.buildError(err)
		return *doResp
	}

	return *doResp
}

// DoStream выполняет HTTP-запрос и возвращает stream тела ответа.
// Используй для скачивания файлов — данные НЕ загружаются в память.
//
// ВАЖНО: вызывающая сторона ОБЯЗАНА вызвать DoResponse.Close() после использования!
//
// Пример:
//
//	resp := client.Get("/files/123").DoStream(ctx)
//	if resp.HasError() { return resp.Error }
//	defer resp.Close()
//	io.Copy(dst, resp.Stream.Reader)
func (c *HttpClient) DoStream(ctx context.Context) DoResponse {
	doResp, err := c.doRequest(ctx)
	if err != nil {
		return DoResponse{Error: err}
	}

	c.runAfterHooks(ctx)

	// НЕ закрываем resp.Body — передаём ownership вызывающей стороне

	if !doResp.IsSuccess() {
		// При ошибке читаем максимум 64KB для диагностики и закрываем
		body, _ := io.ReadAll(io.LimitReader(doResp.httpResp.Body, 65536))
		_ = doResp.httpResp.Body.Close()
		c.clientContext.ResponseBody = body
		doResp.Body = body

		err = c.parseResponse(ctx, body, false)
		if err != nil {
			doResp.Error = c.buildError(err)
		}

		return *doResp
	}

	doResp.Stream = &StreamBody{
		Reader:      doResp.httpResp.Body,
		Size:        doResp.httpResp.ContentLength,
		ContentType: doResp.httpResp.Header.Get("Content-Type"),
		Filename:    extractFilename(doResp.httpResp),
	}

	return *doResp
}

func (c *HttpClient) parseResponse(ctx context.Context, body []byte, isSuccess bool) error {
	if len(body) == 0 || len(c.responseTargets) == 0 {
		return nil
	}

	var lastErr error
	for _, target := range c.responseTargets {
		var err error
		switch target.format {
		case formatJSON:
			err = json.Unmarshal(body, target.value)
		case formatXML:
			err = xml.Unmarshal(body, target.value)
		}
		if err == nil {
			return nil
		}
		lastErr = err
	}

	// ни один target не подошёл
	c.errLog(ctx, "unmarshal response error", lastErr.Error())

	if !isSuccess {
		s := string(body)
		if len(s) > maxBodyErrorResp {
			s = s[:maxBodyErrorResp]
		}
		return errors.New(s)
	}

	return nil
}

// doRequest выполняет HTTP-запрос и возвращает *http.Response.
// ВАЖНО! Вызывающая сторона отвечает за закрытие httpResp.Body !!!.
func (c *HttpClient) doRequest(ctx context.Context) (*DoResponse, error) {
	doResp := DoResponse{
		Headers: make(map[string][]string),
	}

	if err := ctx.Err(); err != nil {
		c.errLog(ctx, "контекст завершён", err.Error())
		return nil, c.buildError(err)
	}

	c.clientContext.RequestStartTime = time.Now()
	c.clientContext.Context = ctx

	cli := httpCli
	if c.insecureSkipVerify {
		cli = httpCliInsecure
	}

	timeout, source, err := c.determineTimeout(ctx, cli)
	if err != nil {
		c.errLog(ctx, "timeout error", err.Error())
		return nil, c.buildError(err)
	}
	c.timeout = timeout
	c.timeoutSource = source

	ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)

	req, err := http.NewRequestWithContext(ctxWithTimeout, c.clientContext.RequestMethod, c.clientContext.RequestURL, nil)
	if err != nil {
		cancel()
		c.errLog(ctx, "failed to create request", err.Error())
		return nil, c.buildError(err)
	}

	// Подготовка тела запроса (до Before-хуков, чтобы RequestBody был доступен в хуках)
	var bodyReader io.ReadCloser
	var bodyContentType string

	switch {
	case len(c.clientContext.RequestFiles) > 0:
		// Multipart (upload файлов) — не сохраняем в RequestBody (стрим)
		var err error
		bodyReader, bodyContentType, err = c.buildMultipartBody(ctx)
		if err != nil {
			cancel()
			c.errLog(ctx, "failed to build multipart body", err.Error())
			return nil, c.buildError(err)
		}

	case len(c.formData) > 0 && c.payload == nil:
		// Form data (application/x-www-form-urlencoded)
		formValues := url.Values{}
		for k, v := range c.formData {
			formValues.Set(k, v)
		}
		c.clientContext.RequestBody = []byte(formValues.Encode())
		bodyReader = io.NopCloser(bytes.NewReader(c.clientContext.RequestBody))
		bodyContentType = "application/x-www-form-urlencoded"

	case c.payload != nil:
		// JSON/XML payload
		var body []byte

		switch c.bodyFormat {
		case formatXML:
			body, err = xml.Marshal(c.payload)
			if err != nil {
				cancel()
				err = fmt.Errorf("xml marshal payload error: %w", err)
				c.errLog(ctx, fmt.Sprintf("failed to marshal payload %T to xml", c.payload), err.Error())
				return nil, c.buildError(err)
			}
			bodyContentType = "application/xml"
		case formatJSON, "":
			body, err = json.Marshal(c.payload)
			if err != nil {
				cancel()
				err = fmt.Errorf("json marshal payload error: %w", err)
				c.errLog(ctx, fmt.Sprintf("failed to marshal payload %T to json", c.payload), err.Error())
				return nil, c.buildError(err)
			}
			bodyContentType = "application/json"
		}

		c.clientContext.RequestBody = body
		bodyReader = io.NopCloser(bytes.NewReader(body))
	}

	// Before-хуки (RequestBody уже заполнен)
	for _, hook := range c.beforeHooks {
		if err := hook(c.clientContext); err != nil {
			c.errLog(ctx, "ошибка Before-хука", err.Error())
		}
	}

	// Заголовки
	for key, value := range c.clientContext.RequestHeaders {
		req.Header.Set(key, value)
	}

	// Query-параметры
	q := req.URL.Query()
	for k, v := range c.clientContext.RequestQueryParams {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()

	// Устанавливаем тело и Content-Type
	if bodyReader != nil {
		req.Body = bodyReader
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", bodyContentType)
		}
	}

	resp, err := cli.Do(req) //nolint:bodyclose // Body закрывается в Do() и DoStream()
	if err != nil {
		cancel()
		c.errLog(ctx, "failed to execute request", err.Error())
		return nil, c.buildError(err)
	}

	// Оборачиваем Body, чтобы cancel вызывался при закрытии
	resp.Body = &cancelOnClose{
		ReadCloser: resp.Body,
		cancel:     cancel,
	}

	// Заполняем DoResponse
	doResp.Status = resp.Status
	doResp.StatusCode = resp.StatusCode
	doResp.Headers = copyHeaders(resp.Header)

	// Обновляем контекст
	c.clientContext.ResponseStatusCode = resp.StatusCode
	c.clientContext.ResponseHeaders = doResp.Headers

	doResp.httpResp = resp

	return &doResp, nil
}

// cancelOnClose оборачивает io.ReadCloser и вызывает cancel при Close.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()
	return err
}

func (c *HttpClient) runAfterHooks(ctx context.Context) {
	for _, hook := range c.afterHooks {
		if err := hook(c.clientContext); err != nil {
			c.errLog(ctx, "ошибка After-хука", err.Error())
		}
	}
}

func (c *HttpClient) buildMultipartBody(_ context.Context) (io.ReadCloser, string, error) {
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)
	contentType := writer.FormDataContentType()

	go func() {
		defer func() {
			_ = pw.Close()
			_ = writer.Close()
		}()

		for _, file := range c.clientContext.RequestFiles {
			fieldName := file.FieldName
			if fieldName == "" {
				fieldName = "file"
			}

			var part io.Writer
			var err error
			if file.ContentType != "" {
				h := make(textproto.MIMEHeader)
				h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, file.FileName))
				h.Set("Content-Type", file.ContentType)
				part, err = writer.CreatePart(h)
			} else {
				part, err = writer.CreateFormFile(fieldName, file.FileName)
			}

			if err != nil {
				pw.CloseWithError(fmt.Errorf("failed to create form file: %w", err))
				return
			}

			if _, err = io.Copy(part, file.Reader); err != nil {
				pw.CloseWithError(fmt.Errorf("failed to copy file content: %w", err))
				return
			}
		}

		if c.payload != nil { //nolint:nestif
			if fields, ok := c.payload.(map[string]string); ok {
				for key, value := range fields {
					if err := writer.WriteField(key, value); err != nil {
						pw.CloseWithError(fmt.Errorf("failed to write form field %s: %w", key, err))
						return
					}
				}
			}
		}
	}()

	return pr, contentType, nil
}
