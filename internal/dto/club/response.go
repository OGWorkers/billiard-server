package club

type ClubResponse struct {
	ID          int64   `json:"id"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PhotoURL    *string `json:"photoUrl,omitempty"`

	Managers []ClubManagerDTO `json:"managers,omitempty"`

	Country   string   `json:"country"`
	City      string   `json:"city"`
	Address   string   `json:"address"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	TablesCount int `json:"tablesCount"`

	ContactPhone *string `json:"contactPhone"`
}
