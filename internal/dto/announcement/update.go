package announcement

type UpdateAnnouncementRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`

	Price     *float64 `json:"price"`
	PriceType *string  `json:"priceType"`
	Currency  *string  `json:"currency"`

	Category    *string `json:"category"`
	Subcategory *string `json:"subcategory"`

	CountryCode *string `json:"countryCode"`
	City        *string `json:"city"`

	Phone         *string `json:"phone"`
	WhatsAppPhone *string `json:"whatsAppPhone"`

	Condition *string `json:"condition"`

	Images []string `json:"images"`

	Material *string `json:"material,omitempty"`

	Characteristics *CharacteristicsDTO `json:"characteristics"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
