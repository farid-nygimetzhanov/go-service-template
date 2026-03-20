package httpclientwrapper

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"go-service-template/pkg/timeutil"
)

func (c *HttpClient) errLog(ctx context.Context, msg string, errMsg string) {
	slog.ErrorContext(
		ctx,
		"HTTP client failed: "+msg,
		"error", errMsg,
		"url", c.clientContext.RequestURL,
		"method", c.clientContext.RequestMethod,
		"request", c.payload,
		"duration", timeutil.FormatDuration(time.Since(c.clientContext.RequestStartTime)),
		"timeout", timeutil.FormatDuration(c.timeout),
		"timeout_source", c.timeoutSource,
	)
}

func (c *HttpClient) buildError(err error) error {
	var sb strings.Builder
	sb.WriteString("HTTP client request failed: ")
	sb.WriteString(c.clientContext.RequestMethod)
	sb.WriteString(" ")
	sb.WriteString(c.clientContext.RequestURL)

	if c.clientContext.ResponseStatusCode > 0 {
		sb.WriteString(" response_status=")
		sb.WriteString(strconv.Itoa(c.clientContext.ResponseStatusCode))
	}

	if len(c.clientContext.ResponseBody) > 0 {
		sb.WriteString(" response_body=")
		sb.Write(c.clientContext.ResponseBody)
	}

	if err != nil {
		sb.WriteString(" error=")
		sb.WriteString(err.Error())
	}

	return errors.New(sb.String())
}

func copyStringMap(src map[string]string) map[string]string {
	if src == nil {
		return make(map[string]string)
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func copyHeaders(src http.Header) map[string][]string {
	if src == nil {
		return make(map[string][]string)
	}
	dst := make(map[string][]string, len(src))
	for k, v := range src {
		dst[k] = append([]string(nil), v...)
	}
	return dst
}

func extractFilename(resp *http.Response) string {
	if cd := resp.Header.Get("Content-Disposition"); cd != "" { //nolint:nestif
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			if name, ok := params["filename"]; ok {
				return name
			}
		}
	}
	return path.Base(resp.Request.URL.Path)
}
