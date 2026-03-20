package sanitizer

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"unicode/utf8"
)

const (
	MaxLenLogMessageField  = 150
	MaxLenLogMessageString = 250
)

func TrimAttrLargeFields(attr slog.Attr) slog.Attr {
	switch v := attr.Value.Any().(type) {
	case error:
		attr.Value = slog.AnyValue(trimString(v.Error(), MaxLenLogMessageString))
	case fmt.Stringer:
		attr.Value = slog.AnyValue(trimString(v.String(), MaxLenLogMessageString))
	case map[string]interface{}:
		trimLargeFields(v)
		attr.Value = slog.AnyValue(v)
	default:
		if attr.Key == "msg" || attr.Key == "message" {
			attr.Value = slog.AnyValue(trimString(attr.Value.String(), MaxLenLogMessageString))
			return attr
		}

		// Сократим длинные поля
		if len(attr.Value.String()) > MaxLenLogMessageField {
			var data map[string]interface{}
			err := json.Unmarshal([]byte(attr.Value.String()), &data)
			if err != nil {
				return attr
			}

			trimLargeFields(data)

			attr.Value = slog.AnyValue(data)
		}
	}

	return attr
}

func trimLargeFields(data map[string]interface{}) {
	var wg sync.WaitGroup
	wg.Add(1)
	go traverse(data, &wg)
	wg.Wait()
}

func trimString(str string, maxLen int) string {
	if maxLen <= 0 || utf8.RuneCountInString(str) <= maxLen {
		return str
	}

	runes := []rune(str)
	var result string
	if len(runes) > maxLen {
		result = fmt.Sprintf("%s... (len %d)", string(runes[:MaxLenLogMessageField]), utf8.RuneCountInString(str))
	}

	return result
}

func traverse(data interface{}, wg *sync.WaitGroup) {
	defer wg.Done()

	handleValue := func(value interface{}, keyOrIndex interface{}, container interface{}) {
		switch v := value.(type) {
		case string:
			if utf8.RuneCountInString(v) > MaxLenLogMessageField {
				runes := []rune(v)
				truncated := fmt.Sprintf("%s... (len %d)", string(runes[:MaxLenLogMessageField]), utf8.RuneCountInString(v))
				switch c := container.(type) {
				case map[string]interface{}:
					c[keyOrIndex.(string)] = truncated //nolint:forcetypeassert
				case []interface{}:
					c[keyOrIndex.(int)] = truncated //nolint:forcetypeassert
				}
			}
		case map[string]interface{}:
			wg.Add(1)
			go traverse(v, wg)
		case []interface{}:
			wg.Add(1)
			go traverse(v, wg)
		}
	}

	switch v := data.(type) {
	case map[string]interface{}:
		for key, value := range v {
			handleValue(value, key, v)
		}
	case []interface{}:
		for i, value := range v {
			handleValue(value, i, v)
		}
	}
}
