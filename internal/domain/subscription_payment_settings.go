package domain

import "time"

const SubscriptionPaymentSettingsID = 1

type SubscriptionPaymentSettings struct {
	ID int `gorm:"primaryKey"`

	QRImageURL   string `gorm:"size:512;not null"`
	Amount       int64  `gorm:"not null"`
	Currency     string `gorm:"size:3;not null;default:'KZT'"`
	PeriodMonths int    `gorm:"not null;default:1"`
	Instructions string `gorm:"type:text;not null"`

	UpdatedAt time.Time
}
