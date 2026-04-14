package domain

import "time"

type TournamentParticipant struct {
	ID int64 `gorm:"primaryKey"`

	TournamentID int64 `gorm:"index;uniqueIndex:uniq_tournament_user"`
	UserID       int64 `gorm:"index;uniqueIndex:uniq_tournament_user"`

	Seed         int
	Status       TournamentPlayerStatus
	RegisteredAt time.Time

	User User `gorm:"foreignKey:UserID"`
}

type TournamentPlayerStatus string

const (
	PlayerRegistered   TournamentPlayerStatus = "registered"
	PlayerPlaying      TournamentPlayerStatus = "playing"
	PlayerEliminated   TournamentPlayerStatus = "eliminated"
	PlayerDisqualified TournamentPlayerStatus = "disqualified"
)
