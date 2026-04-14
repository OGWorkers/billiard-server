package domain

import "time"

type User struct {
	ID int64 `gorm:"primaryKey"`

	FirstName  string `gorm:"size:100;not null"`
	LastName   string `gorm:"size:100;not null"`
	MiddleName string `gorm:"size:100"`

	PhotoURL *string

	BirthDate *time.Time

	Role UserRole `gorm:"type:varchar(20);default:'user';not null"`

	Email string `gorm:"size:255;uniqueIndex;not null"`
	Phone string `gorm:"size:20;uniqueIndex;not null"`

	Gender Gender `gorm:"type:varchar(10);not null"`

	City string `gorm:"size:100;not null"`

	PasswordHash string `gorm:"size:255;not null"`

	Clubs []Club `gorm:"many2many:club_managers;"`

	CreatedAt time.Time
	UpdatedAt time.Time

	Ratings []Rating      `gorm:"foreignKey:UserID"`
	Stats   []PlayerStats `gorm:"foreignKey:UserID"`
}

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)
