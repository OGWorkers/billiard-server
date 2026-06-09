package domain

import "time"

const SiteContactSettingsID = 1

type SiteContactSettings struct {
	ID int `gorm:"primaryKey"`

	TelegramURL          *string `gorm:"size:512"`
	WhatsAppURL          *string `gorm:"column:whats_app_url;size:512"`
	Phone                *string `gorm:"size:32"`
	Email                *string `gorm:"size:255"`
	Address              *string `gorm:"type:text"`
	Company              *string `gorm:"size:255"`
	Inn                  *string `gorm:"size:20"`
	Kpp                  *string `gorm:"size:20"`
	Ogrn                 *string `gorm:"size:20"`
	LegalAddress         *string `gorm:"type:text"`
	Bank                 *string `gorm:"size:255"`
	Bik                  *string `gorm:"size:20"`
	CorrespondentAccount *string `gorm:"size:32"`
	CheckingAccount      *string `gorm:"size:32"`

	UpdatedAt time.Time
}
