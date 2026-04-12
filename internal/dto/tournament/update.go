package tournament

import (
	"time"
)

type UpdateTournamentRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	ClubID      *int64     `json:"clubId"`
	StartDate   *time.Time `json:"startDate"`
}

type StartTournamentRequest struct {
	ID int64 `json:"id"`
}

type EndTournamentRequest struct {
	ID int64 `json:"id"`
}
