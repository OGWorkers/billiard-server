package dbutil

import (
	"errors"

	"gorm.io/gorm"
)

func FirstPtr[T any](db *gorm.DB, query string, args ...any) (*T, error) {
	var entity T

	err := db.Where(query, args...).First(&entity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &entity, nil
}
