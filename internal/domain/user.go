package domain

import (
	"time"
)

type User struct {
	ID int64 `gorm:"primaryKey"`

	Type UserType `gorm:"type:varchar(20);not null"`

	FirstName  string `gorm:"size:100;not null"`
	LastName   string `gorm:"size:100;not null"`
	MiddleName string `gorm:"size:100"`

	PhotoURL *string

	BirthDate *time.Time

	Role UserRole `gorm:"type:varchar(20);default:'user';not null"`

	Email *string `gorm:"size:255;uniqueIndex"` // nil = почты нет (несколько физлиц без email в БД)
	Phone string `gorm:"size:20;uniqueIndex;not null"`

	Gender Gender `gorm:"type:varchar(10);not null"`

	CountryCode string `gorm:"size:100;not null"`
	City        string `gorm:"size:100;not null"`

	OrganizationName string `gorm:"size:100"`
	OrganizationType string `gorm:"size:10"`
	OrganizationCode string `gorm:"size:20"`

	PasswordHash string `gorm:"size:255;not null" json:"-"`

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
type UserType string

const (
	UserTypePhysical  UserType = "physical"
	UserTypeJuridical UserType = "juridical"
	RoleUser          UserRole = "user"
	RoleAdmin         UserRole = "admin"
)
