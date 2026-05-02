package slug

import "strconv"

const fallbackBase = "n-a"

// ExistsFn — функция-проверка занятости slug (обычно завязана на repo).
type ExistsFn func(candidate string) (bool, error)

// EnsureUnique — выбирает свободный slug, основываясь на name.
// Если базовый slug занят, добавляет суффикс -2, -3, ...
//
// Это первый эшелон — основная защита от коллизий лежит на уникальном индексе в БД.
func EnsureUnique(name string, exists ExistsFn) (string, error) {
	base := Make(name)
	if base == "" {
		base = fallbackBase
	}

	candidate := base
	for i := 2; ; i++ {
		taken, err := exists(candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
		candidate = base + "-" + strconv.Itoa(i)
	}
}
