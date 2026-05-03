package domain

import "time"

type Advertisement struct {
	ID int64 `gorm:"primaryKey"`

	Title    string  `gorm:"size:255;not null"`
	Subtitle *string `gorm:"size:500"`

	ImageURL string `gorm:"size:1000;not null"`
	Href     string `gorm:"size:1000;not null"`

	CTALabel *string `gorm:"size:100"`

	IsExternal bool `gorm:"not null;default:false"`

	// SortOrder — меньше = выше в выдаче. Используется для упорядочивания баннеров.
	SortOrder int `gorm:"not null;default:0;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
