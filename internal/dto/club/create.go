package club

type CreateClubRequest struct {
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description"`

	Country   string  `json:"country" binding:"required"`
	City      string  `json:"city" binding:"required"`
	Address   string  `json:"address" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`

	TablesCount int `json:"tablesCount"`

	ContactPhone *string `json:"contactPhone"`
}
