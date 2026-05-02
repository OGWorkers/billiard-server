package sponsor

type CreateSponsorRequest struct {
	Name     string  `json:"name" binding:"required,min=2"`
	Amount   float64 `json:"amount" binding:"gt=0"`
	Currency string  `json:"currency" binding:"required"`
	Tier     *string `json:"tier,omitempty"`
}
