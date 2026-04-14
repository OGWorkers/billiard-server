package domain

import "time"

type Match struct {
	ID           int64 `gorm:"primaryKey"`
	TournamentID int64 `gorm:"index"`

	BracketID  int64 `gorm:"index"`
	Round      int   `gorm:"index"`
	MatchOrder int   `gorm:"index"`

	Stage string

	Player1ID *int64
	Player2ID *int64
	WinnerID  *int64

	NextMatchID *int64

	Status MatchStatus `gorm:"type:varchar(20);index"`

	StartDate *time.Time
	EndDate   *time.Time
}

type MatchStatus string

const (
	MatchStatusBye      MatchStatus = "bye"
	MatchStatusPending  MatchStatus = "pending"
	MatchStatusReady    MatchStatus = "ready"
	MatchStatusOngoing  MatchStatus = "ongoing"
	MatchStatusFinished MatchStatus = "finished"
	MatchStatusLocked   MatchStatus = "locked"
)
