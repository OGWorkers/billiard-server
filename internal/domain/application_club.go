package domain

import "time"

// ClubApplicationBranch — дополнительный филиал в заявке на создание клуба.
type ClubApplicationBranch struct {
	City         string   `json:"city"`
	Address      string   `json:"address"`
	ContactPhone *string  `json:"contactPhone,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
}

// ApplicationClub — заявка на создание клуба (модерация администратором).
type ApplicationClub struct {
	ID     int64 `gorm:"primaryKey"`
	UserID int64 `gorm:"not null"`
	User   User  `gorm:"foreignKey:UserID"`

	Status       AppStatus `gorm:"type:varchar(20);default:'pending_review'"`
	AdminComment string    `gorm:"size:255"`

	Name        string `gorm:"size:200;not null"`
	Description string `gorm:"type:text"`
	CountryCode string `gorm:"size:10;not null"`
	City        string `gorm:"size:100;not null"`
	Address     string `gorm:"size:255;not null"`
	Latitude    *float64
	Longitude   *float64
	ContactPhone *string `gorm:"size:50"`

	BranchesJSON string `gorm:"type:text;column:branches_json"`

	ClubID *int64 `gorm:"default:null"`
	Club   *Club  `gorm:"foreignKey:ClubID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
