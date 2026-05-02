package sponsor

type UpdateSponsorRequest struct {
	Name     *string  `json:"name,omitempty" binding:"omitempty,min=2"`
	Amount   *float64 `json:"amount,omitempty" binding:"omitempty,gt=0"`
	Currency *string  `json:"currency,omitempty"`
	Tier     *string  `json:"tier,omitempty"`
}
