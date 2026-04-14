package tournament

import (
	"billiard-server/internal/domain"
	"time"
)

type TournamentResponse struct {
	ID int64 `json:"id"`

	Title       string `json:"title"`
	Description string `json:"description"`

	ClubID int64             `json:"clubId"`
	Club   TournamentClubDTO `json:"club"`

	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`

	ParticipantsCount int    `json:"participantsCount"`
	Status            string `json:"status"`

	Players []domain.TournamentParticipant `json:"players,omitempty"`

	Matches []domain.Match `json:"matches,omitempty"`
}
