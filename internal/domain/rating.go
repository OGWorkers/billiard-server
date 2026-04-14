package domain

import "time"

type Rating struct {
	ID int64 `gorm:"primaryKey"`

	UserID           int64 `gorm:"not null;uniqueIndex:idx_user_category"`
	RatingCategoryID int64 `gorm:"not null;index;uniqueIndex:idx_user_category"`

	Value int64 `gorm:"default:1000"`

	CreatedAt time.Time
	UpdatedAt time.Time

	RatingCategory RatingCategory `gorm:"foreignKey:RatingCategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}
