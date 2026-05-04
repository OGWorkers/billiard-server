package announcement

type CreateAnnouncementRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description" binding:"required,min=10,max=5000"`

	Price     float64 `json:"price" binding:"gte=0"`
	PriceType string  `json:"priceType" binding:"required"`
	Currency  string  `json:"currency"`

	Category    string `json:"category" binding:"required"`
	Subcategory string `json:"subcategory"`

	CountryCode string `json:"countryCode" binding:"required"`
	City        string `json:"city" binding:"required"`

	Phone         string  `json:"phone" binding:"required"`
	WhatsAppPhone *string `json:"whatsAppPhone"`

	// Для equipment обязательно проверяется в validateCreate; для coach/master выставляется по умолчанию.
	Condition string `json:"condition"`

	Images []string `json:"images"`

	// Единое поле фронта «материал» → ballMaterial / tableMaterial / cueMaterial по подкатегории.
	Material *string `json:"material,omitempty"`

	Characteristics *CharacteristicsDTO `json:"characteristics"`
}
