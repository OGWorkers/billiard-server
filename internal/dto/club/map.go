package club

// MapMarker — маркер филиала на карте (id — идентификатор филиала).
type MapMarker struct {
	ID       int64   `json:"id"`
	ClubID   int64   `json:"clubId"`
	ClubSlug string  `json:"clubSlug"`
	ClubName string  `json:"clubName"`
	City     string  `json:"city"`
	Address  string  `json:"address"`
	// ContactPhone — телефон именно этого филиала (может отличаться от клубного).
	ContactPhone *string `json:"contactPhone,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
