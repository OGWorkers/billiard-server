package domain

import "time"

type Notification struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"index"`
	Title     string
	Message   string
	IsRead    bool `gorm:"default:false"`
	CreatedAt time.Time
}
