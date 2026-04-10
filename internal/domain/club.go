package domain

import "time"

type Club struct {
	ID          int64  `json:"id" gorm:"primaryKey"`
	Name        string `json:"name" gorm:"size:255;not null"`
	Description string `json:"description" gorm:"type:text"`
	PhotoURL    string `json:"photoUrl"`

	Managers []User `json:"managers,omitempty" gorm:"many2many:club_managers;"`

	Country   string  `json:"country" gorm:"size:100"`
	City      string  `json:"city" gorm:"size:100"`
	Address   string  `json:"address" gorm:"size:255"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	TablesCount int `json:"tablesCount"`

	ContactPhone *string `json:"contactPhone"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
