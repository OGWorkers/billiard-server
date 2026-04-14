package domain

import "time"

type Tournament struct {
	ID int64 `gorm:"primaryKey"`

	BracketID int64

	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`

	ClubID int64 `gorm:"index"`
	Club   Club  `gorm:"foreignKey:ClubID"`

	Format TournamentFormat `gorm:"type:varchar(20)"`
	Status TournamentStatus `gorm:"index"`

	StartDate *time.Time
	EndDate   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

type TournamentFormat string

const (
	FormatSingleElimination TournamentFormat = "single_elimination"
)

type TournamentStatus string

const (
	TournamentStatusUpcoming TournamentStatus = "upcoming"
	TournamentStatusOngoing  TournamentStatus = "ongoing"
	TournamentStatusFinished TournamentStatus = "finished"
)
