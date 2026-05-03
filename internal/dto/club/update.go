package club

type UpdateClubRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=3"`
	Description *string `json:"description"`
	PhotoURL    *string `json:"photoUrl,omitempty"`

	CountryCode *string  `json:"countryCode"`
	City        *string  `json:"city"`
	Address     *string  `json:"address"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`

	ContactPhone *string `json:"contactPhone"`
}
