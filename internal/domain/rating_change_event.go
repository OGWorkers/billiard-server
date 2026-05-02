package domain

import "time"

// RatingChangeEvent — атомарное изменение рейтинга (для суммы за скользящие 24 ч и времени последнего изменения).
type RatingChangeEvent struct {
	ID int64 `gorm:"primaryKey"`

	UserID           int64 `gorm:"not null;index:idx_rce_cat_user_created"`
	RatingCategoryID int64 `gorm:"not null;index:idx_rce_cat_user_created"`
	Delta            int64 `gorm:"not null"`

	CreatedAt time.Time `gorm:"not null;index:idx_rce_cat_user_created"`
}
