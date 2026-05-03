package domain

import "time"

type Club struct {
	ID          int64  `gorm:"primaryKey"`
	Slug        string `gorm:"size:255;uniqueIndex"`
	Name        string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`
	PhotoURL    *string

	Managers []User `gorm:"many2many:club_managers;constraint:OnDelete:CASCADE;"`

	Branches []ClubBranch `gorm:"foreignKey:ClubID"`

	Country   string `gorm:"size:100"`
	City      string `gorm:"size:100"`
	Address   string `gorm:"size:255"`
	Latitude  *float64 `gorm:"type:double precision"`
	Longitude *float64 `gorm:"type:double precision"`

	ContactPhone *string

	CreatedAt time.Time
	UpdatedAt time.Time
}
