package tournament

import (
	"billiard-server/internal/domain"
	"time"
)

type TournamentResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`

	Title       string `json:"title"`
	Description string `json:"description"`

	// nil — нет обложки; фронт рисует дефолт (иконка/заглушка).
	CoverURL *string `json:"coverUrl,omitempty"`

	ClubID int64             `json:"clubId"`
	Club   TournamentClubDTO `json:"club"`

	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`

	ParticipantsCount int    `json:"participantsCount"`
	Status            string `json:"status"`

	Players []TournamentParticipantDTO `json:"players,omitempty"`

	Matches []domain.Match `json:"matches,omitempty"`
}
