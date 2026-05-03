package club

// CreateClubAdditionalBranchRequest — дополнительный филиал при создании клуба (главный задаётся полями клуба city/address/...).
type CreateClubAdditionalBranchRequest struct {
	City    string `json:"city" binding:"required"`
	Address string `json:"address" binding:"required"`

	ContactPhone *string  `json:"contactPhone"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
}

type CreateClubRequest struct {
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description"`

	CountryCode string   `json:"countryCode" binding:"required"`
	City        string   `json:"city" binding:"required"`
	Address     string   `json:"address" binding:"required"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`

	ContactPhone *string `json:"contactPhone"`

	// Branches — необязательные дополнительные филиалы (без основного; он совпадает с данными клуба выше).
	Branches []CreateClubAdditionalBranchRequest `json:"branches,omitempty"`
}
