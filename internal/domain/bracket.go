package domain

import "time"

type Bracket struct {
	ID           int64
	TournamentID int64 `gorm:"not null;uniqueIndex"`

	Type     BracketType
	Rounds   int
	IsLocked bool

	MatchesRule MatchesRule
	TargetValue int

	CreatedAt     time.Time
	HasThirdPlace bool `gorm:"default:false"`
}

type MatchesRule string

const (
	MatchRuleRaceTo MatchesRule = "race_to"
	MatchRuleBestOf MatchesRule = "best_of"
)

type BracketType string

const (
	BracketSingleElimination BracketType = "single_elimination"
)
