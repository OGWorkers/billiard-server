package domain

import (
	"time"
)

type Stats struct {
	ID          int64 `gorm:"primaryKey"`
	Users       int64
	Clubs       int64
	Tournaments int64
	UpdatedAt   time.Time
}
