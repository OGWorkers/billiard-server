package tournament

import (
	"time"

	"billiard-server/internal/domain"
)

type ListQuery struct {
	Page  int
	Limit int

	ClubID        *int64
	ParticipantID *int64
	ManagerID     *int64

	Status *domain.TournamentStatus

	Search *string

	DateFrom *time.Time
	DateTo   *time.Time

	Sort  *string
	Order *string
}
