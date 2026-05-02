package geocoding

import "strings"

// ComposeQuery собирает строку запроса для геокодера (адрес → город → страна).
func ComposeQuery(country, city, address string) string {
	var parts []string
	for _, p := range []string{address, city, country} {
		t := strings.TrimSpace(p)
		if t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, ", ")
}
