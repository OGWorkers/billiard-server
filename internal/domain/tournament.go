package domain

import "time"

type Tournament struct {
	ID int64 `gorm:"primaryKey"`

	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`

	ClubID int64
	Club   Club `gorm:"foreignKey:ClubID"`

	StartDate *time.Time
	EndDate   *time.Time

	Status TournamentStatus `gorm:"type:varchar(20)"`

	Players []User  `gorm:"many2many:tournament_players;constraint:OnDelete:CASCADE;"`
	Matches []Match `gorm:"foreignKey:TournamentID;constraint:OnDelete:CASCADE;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

type TournamentStatus string

const (
	TournamentStatusUpcoming TournamentStatus = "upcoming"
	TournamentStatusOngoing  TournamentStatus = "ongoing"
	TournamentStatusFinished TournamentStatus = "finished"
)
