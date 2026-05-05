package tournament

import (
	"time"
)

type TournamentListResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`

	Title        string `json:"title"`
	Description  string `json:"description"`
	BilliardType string `json:"billiardType"`
	Scale        string `json:"scale"`

	CoverURL *string `json:"coverUrl,omitempty"`

	Club TournamentClubDTO `json:"club"`

	BranchID *int64               `json:"branchId,omitempty"`
	Branch   *TournamentBranchDTO `json:"branch,omitempty"`

	StartDate *time.Time `json:"startDate"`
	EndDate   *time.Time `json:"endDate"`

	Status string `json:"status"`

	ParticipantsCount int `json:"participantsCount"`
}

type PaginationMeta struct {
	Total       int64 `json:"total"`
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	TotalPages  int   `json:"totalPages"`
	HasNextPage bool  `json:"hasNextPage"`
	HasPrevPage bool  `json:"hasPrevPage"`
}

type PaginatedTournaments struct {
	Data []TournamentListResponse `json:"data"`
	Meta PaginationMeta           `json:"meta"`
}
