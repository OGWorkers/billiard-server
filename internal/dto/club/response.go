package club

import (
	"billiard-server/internal/domain"
)

type ClubResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PhotoURL    *string `json:"photoUrl,omitempty"`

	Managers []domain.User `json:"managers,omitempty"`

	Country   string  `json:"country"`
	City      string  `json:"city"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	TablesCount int `json:"tablesCount"`

	ContactPhone *string `json:"contactPhone"`
}
