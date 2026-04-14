package domain

type RatingCategory struct {
	ID          int64  `gorm:"primaryKey"`
	Code        string `gorm:"unique;not null"`
	Name        string
	Description string
}
