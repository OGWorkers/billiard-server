package domain

import "time"

type AppStatus string

const (
	AppStatusPending   AppStatus = "pending"
	AppStatusApproved  AppStatus = "approved"
	AppStatusRejected  AppStatus = "rejected"
	AppStatusCancelled AppStatus = "cancelled"
)

type ApplicationJuridical struct {
	ID int64 `gorm:"primaryKey"`
	UserID int64 `gorm:"not null"`
	User User `gorm:"foreignKey:UserID"`

	OrganizationName string `gorm:"size:100"`
	OrganizationType string `gorm:"type:varchar(3)"`
	OrganizationCode string `gorm:"size:20"`

	ClubID *int64 `gorm:"default:null"`
	Club   *Club  `gorm:"foreignKey:ClubID"`

	Status AppStatus `gorm:"type:varchar(20);default:'pending'"`

	AdminComment string `gorm:"size:100"`
	
	CreatedAt time.Time
	UpdatedAt time.Time
}