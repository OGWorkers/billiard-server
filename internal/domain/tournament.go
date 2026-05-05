package domain

import "time"

type Tournament struct {
	ID int64 `gorm:"primaryKey"`

	Slug string `gorm:"size:255;uniqueIndex"`

	Title        string `gorm:"size:255;not null"`
	Description  string `gorm:"type:text"`
	BilliardType string `gorm:"size:64"`
	Scale        string `gorm:"size:64"`

	ClubID int64 `gorm:"index"`
	Club   Club  `gorm:"foreignKey:ClubID"`

	// BranchID — площадка турнира; для старых записей может быть NULL до бэкапа миграции.
	BranchID *int64      `gorm:"index"`
	Branch   *ClubBranch `gorm:"foreignKey:BranchID"`

	Status       TournamentStatus        `gorm:"index"`
	Participants []TournamentParticipant `gorm:"foreignKey:TournamentID"`

	StartDate *time.Time
	EndDate   *time.Time

	// URL обложки (после загрузки через /uploads); nil — нет обложки, на фронте плейсхолдер/иконка.
	CoverURL *string `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time

	Bracket Bracket `gorm:"foreignKey:TournamentID;constraint:OnDelete:CASCADE"`
}

type TournamentStatus string

const (
	TournamentStatusUpcoming TournamentStatus = "upcoming"
	TournamentStatusOngoing  TournamentStatus = "ongoing"
	TournamentStatusFinished TournamentStatus = "finished"
)

func IsValidTournamentStatus(status TournamentStatus) bool {
	switch status {
	case TournamentStatusUpcoming, TournamentStatusOngoing, TournamentStatusFinished:
		return true
	default:
		return false
	}
}

const (
	BilliardTypeRussianPyramid = "russian_pyramid"
	BilliardTypeAmericanPool   = "american_pool"
	BilliardTypeSnooker        = "snooker"
	BilliardTypeCarom          = "carom"
)

func IsValidBilliardType(v string) bool {
	switch v {
	case BilliardTypeRussianPyramid, BilliardTypeAmericanPool, BilliardTypeSnooker, BilliardTypeCarom:
		return true
	default:
		return false
	}
}

const (
	TournamentScaleOpen     = "open"
	TournamentScaleCity     = "city"
	TournamentScaleRegional = "regional"
	TournamentScaleNational = "national"
)

func IsValidTournamentScale(v string) bool {
	switch v {
	case TournamentScaleOpen, TournamentScaleCity, TournamentScaleRegional, TournamentScaleNational:
		return true
	default:
		return false
	}
}
