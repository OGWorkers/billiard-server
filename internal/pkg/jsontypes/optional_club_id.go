package jsontypes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// OptionalClubID разбирает значение (поля clubId или club в DTO): число, строку с числом, null или отсутствие поля.
// Нужен, потому что encoding/json не приводит строку "5" к int64, а фронты часто шлют id строкой.
type OptionalClubID struct {
	defined bool
	value   *int64
}

// Defined true, если ключ clubId присутствовал в JSON (включая null).
func (o OptionalClubID) Defined() bool {
	return o.defined
}

// Ptr возвращает указатель на id клуба или nil, если клуб не выбран.
func (o OptionalClubID) Ptr() *int64 {
	if !o.defined || o.value == nil {
		return nil
	}
	return o.value
}

func (o *OptionalClubID) UnmarshalJSON(data []byte) error {
	o.defined = false
	o.value = nil
	data = bytes.TrimSpace(data)
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	o.defined = true
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if s == "" {
			o.value = nil
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("некорректный идентификатор клуба: ожидается целое число")
		}
		o.value = &n
		return nil
	}
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		o.value = &n
		return nil
	}
	var f float64
	if err := json.Unmarshal(data, &f); err == nil {
		ni := int64(f)
		if float64(ni) != f {
			return fmt.Errorf("clubId must be an integer")
		}
		o.value = &ni
		return nil
	}
	return fmt.Errorf("clubId must be a number or numeric string")
}
