package domain

import "time"

type Sponsor struct {
	ID int64 `gorm:"primaryKey"`

	Name string `gorm:"size:255;not null"`

	Amount   float64         `gorm:"not null"`
	Currency SponsorCurrency `gorm:"type:varchar(10);not null"`

	Tier SponsorTier `gorm:"type:varchar(20);default:'regular';not null;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type SponsorCurrency string

const (
	SponsorCurrencyKZT SponsorCurrency = "KZT"
	SponsorCurrencyRUB SponsorCurrency = "RUB"
)

func IsValidSponsorCurrency(c SponsorCurrency) bool {
	switch c {
	case SponsorCurrencyKZT, SponsorCurrencyRUB:
		return true
	default:
		return false
	}
}

type SponsorTier string

const (
	SponsorTierRegular  SponsorTier = "regular"
	SponsorTierFeatured SponsorTier = "featured"
)

func IsValidSponsorTier(t SponsorTier) bool {
	switch t {
	case SponsorTierRegular, SponsorTierFeatured:
		return true
	default:
		return false
	}
}
