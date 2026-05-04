package contact

import (
	"strings"
	"unicode"
)

// NormalizeWhatsAppForStorage возвращает номер для колонки whats_app_phone:
// nil, если отдельный WhatsApp не нужен (пусто или совпадает с основным после нормализации).
func NormalizeWhatsAppForStorage(mainPhone string, whatsApp *string) *string {
	if whatsApp == nil {
		return nil
	}
	w := strings.TrimSpace(*whatsApp)
	if w == "" {
		return nil
	}
	if phonesEqualForWhatsApp(mainPhone, w) {
		return nil
	}
	return &w
}

func phonesEqualForWhatsApp(a, b string) bool {
	return normalizePhoneKey(a) == normalizePhoneKey(b)
}

func normalizePhoneKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
