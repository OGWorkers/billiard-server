package domain

import "time"

type Bracket struct {
	ID           int64
	TournamentID int64 `gorm:"not null;uniqueIndex"`

	Type     BracketType
	Rounds   int
	IsLocked bool

	CreatedAt time.Time
}

type BracketType string

const (
	BracketSingleElimination BracketType = "single_elimination"
)
