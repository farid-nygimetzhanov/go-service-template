package sanitizer

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Список чувствительных ключей
var sensitiveKeys = []string{
	"password", "pass", "pwd", "token", "access_token", "accessToken", "refresh_token", "refreshToken",
	"id_token", "idToken", "auth_token", "authToken", "apikey", "api_key", "authorization", "auth",
	"card_number", "cardNumber", "cvc", "cvv", "pin", "secret", "iban", "ssn", "acc", "acc_number", "accNumber",
	"account_number", "accountNumber", "bank_account", "bankAccount", "phone", "email", "dob", "birthdate", "account",
}

// SanitizeBody логика маскировки тела
func SanitizeBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	var jsonBody interface{}
	if err := json.Unmarshal(body, &jsonBody); err != nil {
		return "[unreadable body]"
	}

	keyMap := makeKeyMap(sensitiveKeys)
	sanitized := sanitizeJSON(jsonBody, keyMap)

	out, err := json.Marshal(sanitized)
	if err != nil {
		return "[error sanitizing body]"
	}

	return string(out)
}

// Преобразуем в lowercase map для быстрого поиска
func makeKeyMap(keys []string) map[string]struct{} {
	out := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		out[strings.ToLower(key)] = struct{}{}
	}
	return out
}

// Рекурсивная функция маскировки
func sanitizeJSON(data interface{}, sensitiveKeys map[string]struct{}) interface{} {
	switch val := data.(type) {
	case map[string]interface{}:
		for k, v := range val {
			lowerKey := strings.ToLower(k)
			if _, ok := sensitiveKeys[lowerKey]; ok {
				val[k] = describeValue(v)
			} else {
				val[k] = sanitizeJSON(v, sensitiveKeys)
			}
		}
		return val

	case []interface{}:
		for i, v := range val {
			val[i] = sanitizeJSON(v, sensitiveKeys)
		}
		return val

	default:
		return val
	}
}

// Формат вывода замаскированных значений
func describeValue(v interface{}) string {
	switch vv := v.(type) {
	case string:
		return maskString(vv)
	case float64:
		strNum := fmt.Sprintf("%.0f", vv)
		return maskString(strNum)
	case []interface{}:
		return fmt.Sprintf("[sanitized array, length: %d]", len(vv))
	case map[string]interface{}:
		return fmt.Sprintf("[sanitized object, length: %d]", len(vv))
	case map[interface{}]interface{}:
		return fmt.Sprintf("[sanitized object, length: %d]", len(vv))
	default:
		return "[sanitized unknown type]"
	}
}
