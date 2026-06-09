package jsontypes

import (
	"encoding/json"
)

// OptionalString различает отсутствие поля в JSON и явный null.
type OptionalString struct {
	defined bool
	value   *string
}

func (o OptionalString) Defined() bool {
	return o.defined
}

func (o OptionalString) Ptr() *string {
	if !o.defined {
		return nil
	}
	return o.value
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.defined = false
	o.value = nil

	if string(data) == "null" {
		o.defined = true
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	o.defined = true
	o.value = &s
	return nil
}
