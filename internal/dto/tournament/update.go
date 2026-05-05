package tournament

import (
	"time"
)

type UpdateTournamentRequest struct {
	Title        *string    `json:"title"`
	Description  *string    `json:"description"`
	BilliardType *string    `json:"billiardType"`
	Scale        *string    `json:"scale"`
	ClubID       *int64     `json:"clubId"`
	BranchID     *int64     `json:"branchId"`
	StartDate    *time.Time `json:"startDate"`
	// Смена/сброс обложки. Пустая строка или null — убрать обложку.
	CoverURL *string               `json:"coverUrl,omitempty"`
	Bracket  *UpdateBracketRequest `json:"bracket"`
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
