package announcement

import "time"

type AnnouncementSellerDTO struct {
	ID        int64   `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	PhotoURL  *string `json:"photoUrl,omitempty"`
}

type AnnouncementResponse struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`

	Title       string `json:"title"`
	Description string `json:"description"`

	Price     float64 `json:"price"`
	PriceType string  `json:"priceType"`
	Currency  string  `json:"currency"`

	Category    string `json:"category"`
	Subcategory string `json:"subcategory,omitempty"`

	Status string `json:"status"`

	CountryCode string `json:"countryCode"`
	City        string `json:"city"`

	Phone         string  `json:"phone"`
	WhatsAppPhone *string `json:"whatsAppPhone,omitempty"`

	Condition string `json:"condition"`

	Images []string `json:"images"`

	Characteristics *CharacteristicsDTO `json:"characteristics,omitempty"`

	Seller AnnouncementSellerDTO `json:"seller"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
