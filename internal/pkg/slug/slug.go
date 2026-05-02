package slug

import (
	"strings"
	"unicode"
)

const MaxLength = 200

// translitMap — ru/kz → латиница. Правила фиксированные, менять нельзя:
// иначе новые и старые slug'и расходятся по качеству.
var translitMap = map[rune]string{
	// русский
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e",
	'ё': "yo", 'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k",
	'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r",
	'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "h", 'ц': "ts",
	'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y", 'ь': "",
	'э': "e", 'ю': "yu", 'я': "ya",

	// казахский (специфичные символы)
	'ә': "a", 'ғ': "g", 'қ': "k", 'ң': "n", 'ө': "o",
	'ұ': "u", 'ү': "u", 'һ': "h", 'і': "i",
}

// Make нормализует строку в slug:
//   - приводит к нижнему регистру
//   - транслитерирует кириллицу (ru/kz) в латиницу
//   - всё, что не [a-z0-9], заменяет дефисом
//   - схлопывает повторяющиеся дефисы и обрезает по краям
//   - обрезает до MaxLength символов
func Make(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(s))

	for _, r := range s {
		if t, ok := translitMap[r]; ok {
			b.WriteString(t)
			continue
		}
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case unicode.IsSpace(r), r == '-', r == '_':
			b.WriteRune('-')
		default:
			b.WriteRune('-')
		}
	}

	out := collapseDashes(b.String())
	out = strings.Trim(out, "-")

	if len(out) > MaxLength {
		out = strings.TrimRight(out[:MaxLength], "-")
	}

	return out
}

func collapseDashes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevDash := false
	for _, r := range s {
		if r == '-' {
			if prevDash {
				continue
			}
			prevDash = true
			b.WriteRune(r)
			continue
		}
		prevDash = false
		b.WriteRune(r)
	}
	return b.String()
}
