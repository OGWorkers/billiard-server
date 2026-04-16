package domain

import (
	"time"
)

type UserSettings struct {
	ID     int64 `gorm:"primaryKey"`
	UserID int64 `gorm:"uniqueIndex"`

	ShowEmail       bool `gorm:"default:false"`
	ShowPhoneNumber bool `gorm:"default:false"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
