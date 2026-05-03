package domain

import "time"

// ClubBranch — филиал клуба (город, адрес, контакты, координаты для карты).
type ClubBranch struct {
	ID     int64 `gorm:"primaryKey"`
	ClubID int64 `gorm:"index;not null"`
	Club   Club  `gorm:"foreignKey:ClubID;constraint:OnDelete:CASCADE"`

	// IsPrimary — «основной» филиал; данные синхронизируются с полями Club (старый API списков/карточки).
	IsPrimary bool `gorm:"index"`

	City    string `gorm:"size:100;not null"`
	Address string `gorm:"size:255;not null"`

	ContactPhone *string
	Latitude     *float64 `gorm:"type:double precision"`
	Longitude    *float64 `gorm:"type:double precision"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
