package announcement

type CreateAnnouncementRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`

	Price     float64 `json:"price" binding:"gte=0"`
	PriceType string  `json:"priceType" binding:"required"`
	Currency  string  `json:"currency"`

	Category    string `json:"category" binding:"required"`
	Subcategory string `json:"subcategory" binding:"required"`

	CountryCode string `json:"countryCode" binding:"required"`
	City        string `json:"city" binding:"required"`

	Phone         string  `json:"phone" binding:"required"`
	WhatsAppPhone *string `json:"whatsAppPhone"`

	Condition string `json:"condition" binding:"required"`

	Images []string `json:"images"`

	Characteristics *CharacteristicsDTO `json:"characteristics"`
}
