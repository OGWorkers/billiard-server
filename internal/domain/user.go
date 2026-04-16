package domain

import (
	"time"

	"gorm.io/gorm"
)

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

	Country string `gorm:"size:100;default:'Казахстан';not null"`
	City    string `gorm:"size:100;not null"`

	PasswordHash string `gorm:"size:255;not null"`

	Clubs []Club `gorm:"many2many:club_managers;"`

	CreatedAt time.Time
	UpdatedAt time.Time

	Stats []PlayerStats `gorm:"foreignKey:UserID"`

	Settings UserSettings `gorm:"constraint:OnDelete:CASCADE;"`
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

func (u *User) AfterCreate(tx *gorm.DB) error {
	var category RatingCategory

	if err := tx.Where("code = ?", "general").First(&category).Error; err != nil {
		return err
	}

	stats := PlayerStats{
		UserID:           u.ID,
		RatingCategoryID: category.ID,
		Rating:           1000,
	}

	if err := tx.Create(&stats).Error; err != nil {
		return err
	}

	settings := UserSettings{
		UserID: u.ID,
	}

	return tx.Create(&settings).Error
}
