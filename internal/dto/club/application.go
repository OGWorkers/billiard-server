package club

import "time"

type ClubApplicationResponse struct {
	ID           int64      `json:"id"`
	Status       string     `json:"status"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	CountryCode  string     `json:"countryCode"`
	City         string     `json:"city"`
	Address      string     `json:"address"`
	Latitude     *float64   `json:"latitude,omitempty"`
	Longitude    *float64   `json:"longitude,omitempty"`
	ContactPhone *string    `json:"contactPhone,omitempty"`
	Branches     []CreateClubAdditionalBranchRequest `json:"branches,omitempty"`
	ClubID       *int64     `json:"clubId,omitempty"`
	AdminComment string     `json:"adminComment,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}
