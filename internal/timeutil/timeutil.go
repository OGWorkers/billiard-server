package timeutil

import "time"

func ParseDate(v *string) *time.Time {
	if v == nil {
		return nil
	}

	t, err := time.Parse("2006-01-02", *v)
	if err != nil {
		return nil
	}

	return &t
}
