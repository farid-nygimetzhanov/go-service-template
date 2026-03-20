package textutil

import "strings"

func ConcatNonEmpty(str ...string) string {
	parts := make([]string, 0, len(str))

	if len(str) == 0 {
		return ""
	}

	for _, val := range str {
		if val != "" {
			parts = append(parts, val)
		}
	}

	return strings.Join(parts, " ")
}
