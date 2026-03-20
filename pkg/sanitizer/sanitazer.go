package sanitizer

import "fmt"

// maskString маскирует строку, показывая последние 4 символа
func maskString(s string) string {
	length := len(s)
	if length == 0 {
		return ""
	}
	if length < 8 { //nolint:mnd
		// Для коротких строк показываем только последний символ
		return fmt.Sprintf("***%s", s[length-1:]) //nolint:perfsprint
	}
	// Для длинных строк показываем последние 4 символа
	return fmt.Sprintf("***%s", s[length-4:]) //nolint:perfsprint
}
