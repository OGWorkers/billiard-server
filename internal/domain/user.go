package domain

import "time"

type User struct {
	ID int64 `json:"id" gorm:"primaryKey"`

	FirstName  string `json:"firstName" gorm:"size:100;not null"`
	LastName   string `json:"lastName" gorm:"size:100;not null"`
	MiddleName string `json:"middleName,omitempty" gorm:"size:100"`

	BirthDate *time.Time `json:"birthDate,omitempty"`

	Email string `json:"email" gorm:"size:255;uniqueIndex;not null"`
	Phone string `json:"phone" gorm:"size:20;uniqueIndex;not null"`

	Gender Gender `json:"gender" gorm:"type:varchar(10);not null"`

	City string `json:"city" gorm:"size:100;not null"`

	PasswordHash string `json:"-" gorm:"size:255;not null"`

	Rating int `json:"rating" gorm:"default:1000"`

	Clubs []Club `json:"clubs,omitempty" gorm:"many2many:club_managers;"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)
