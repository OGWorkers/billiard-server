package domain

import "time"

type PlayerStats struct {
	ID int64 `gorm:"primaryKey"`

	UserID           int64 `gorm:"not null;index;uniqueIndex:idx_user_category"`
	RatingCategoryID int64 `gorm:"not null;index;uniqueIndex:idx_user_category"`
	Rank             int   `gorm:"->;column:rank;-:migration"`

	Rating        int64 `gorm:"default:1000"`
	MatchesPlayed int64 `gorm:"default:0"`
	Wins          int64 `gorm:"default:0"`
	Losses        int64 `gorm:"default:0"`

	FirstPlaces  int64 `gorm:"default:0"`
	SecondPlaces int64 `gorm:"default:0"`
	ThirdPlaces  int64 `gorm:"default:0"`

	UpdatedAt time.Time
	CreatedAt time.Time

	RatingCategory RatingCategory `gorm:"foreignKey:RatingCategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}
