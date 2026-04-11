package club

import (
	"billiard-server/internal/domain"
)

type CreateClubRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`

	Manager domain.User `json:"manager,omitempty"`

	Country   string  `json:"country"`
	City      string  `json:"city"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	TablesCount int `json:"tablesCount"`

	ContactPhone *string `json:"contactPhone"`
}
