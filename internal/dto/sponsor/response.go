package sponsor

import "time"

type SponsorResponse struct {
	ID int64 `json:"id"`

	Name string `json:"name"`

	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`

	Tier string `json:"tier"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
