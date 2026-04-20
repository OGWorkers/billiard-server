package tournament

import (
	"time"
)

type UpdateTournamentRequest struct {
	Title       *string               `json:"title"`
	Description *string               `json:"description"`
	ClubID      *int64                `json:"clubId"`
	StartDate   *time.Time            `json:"startDate"`
	Bracket     *UpdateBracketRequest `json:"bracket"`
}

type UpdateBracketRequest struct {
	Type          *string `json:"type"`
	MatchesRule   *string `json:"matchesRule"`
	TargetValue   *int    `json:"targetValue"`
	HasThirdPlace *bool   `json:"hasThirdPlace"`
}

type StartTournamentRequest struct {
	ID int64 `json:"id"`
}

type EndTournamentRequest struct {
	ID int64 `json:"id"`
}
