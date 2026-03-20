package sanitizer

import (
	"strings"
)

// Список параметров, которые нужно скрыть в логах
var sensitiveParams = map[string]bool{
	"token":         true,
	"auth":          true,
	"password":      true,
	"key":           true,
	"secret":        true,
	"api_key":       true,
	"access_token":  true,
	"refresh_token": true,
	"jwt":           true,
	"session":       true,
	"cookie":        true,
	"authorization": true,
	"x-api-key":     true,
	"x-auth-token":  true,
	"acc":           true,
	"acc_number":    true,
	"accNumber":     true,
}

// SanitizeQueryParams удаляет чувствительные данные из query параметров
func SanitizeQueryParams(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}

	// Разбиваем строку на пары ключ-значение
	pairs := strings.Split(rawQuery, "&")
	sanitizedPairs := make([]string, 0, len(pairs))

	for _, pair := range pairs {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 { //nolint:mnd
			sanitizedPairs = append(sanitizedPairs, pair)
			continue
		}

		key := strings.ToLower(kv[0])
		// Если параметр чувствительный, маскируем значение
		if sensitiveParams[key] {
			maskedValue := maskString(kv[1])
			sanitizedPairs = append(sanitizedPairs, kv[0]+"="+maskedValue)
		} else {
			sanitizedPairs = append(sanitizedPairs, pair)
		}
	}

	return strings.Join(sanitizedPairs, "&")
}
