package admin

import "time"

type ClubApplicationItem struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"userId"`
	Status       string    `json:"status"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	CountryCode  string    `json:"countryCode"`
	City         string    `json:"city"`
	Address      string    `json:"address"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	ContactPhone *string   `json:"contactPhone,omitempty"`
	Branches     []ClubApplicationBranchItem `json:"branches,omitempty"`
	ClubID       *int64    `json:"clubId,omitempty"`
	ClubName     *string   `json:"clubName,omitempty"`
	AdminComment string    `json:"adminComment,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	User         Applicant `json:"user"`
}

type ClubApplicationBranchItem struct {
	City         string   `json:"city"`
	Address      string   `json:"address"`
	ContactPhone *string  `json:"contactPhone,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
}
