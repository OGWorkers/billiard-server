package tournament

import (
	"time"
)

type TournamentListResponse struct {
	ID int64 `json:"id"`

	Title       string `json:"title"`
	Description string `json:"description"`

	CoverURL *string `json:"coverUrl,omitempty"`

	Club TournamentClubDTO `json:"club"`

	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`

	Status string `json:"status"`

	ParticipantsCount int `json:"participantsCount"`
}
