package domain

import "time"

type Bracket struct {
	ID int64

	TournamentID int64 `gorm:"not null;uniqueIndex"`

	Type     BracketType
	IsLocked bool

	MatchesRule MatchesRule
	TargetValue int

	HasThirdPlace bool `gorm:"default:false"`

	CreatedAt time.Time
	UpdatedAt time.Time

	Matches []Match `gorm:"foreignKey:BracketID;constraint:OnDelete:CASCADE"`
}

type MatchesRule string

const (
	MatchRuleRaceTo MatchesRule = "race_to"
	MatchRuleBestOf MatchesRule = "best_of"
)

type BracketType string

const (
	BracketSingleElimination BracketType = "single_elimination"
	BracketDoubleElimination BracketType = "double_elimination"
)
