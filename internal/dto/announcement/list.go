package announcement

import "time"

type AnnouncementListItem struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`

	Title       string `json:"title"`
	Description string `json:"description"`

	// В списке только fixed: без почасовой/договорной цены (одно поле price, без priceHourly).
	Price     *float64 `json:"price,omitempty"`
	PriceType string   `json:"priceType"`
	Currency  string   `json:"currency"`

	Category    string `json:"category"`
	Subcategory string `json:"subcategory,omitempty"`

	Status string `json:"status"`

	CountryCode string `json:"countryCode"`
	City        string `json:"city"`

	PreviewImage *string `json:"previewImage"`

	Condition string `json:"condition"`

	Characteristics *CharacteristicsDTO `json:"characteristics,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type PaginationMeta struct {
	Total       int64 `json:"total"`
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	TotalPages  int   `json:"totalPages"`
	HasNextPage bool  `json:"hasNextPage"`
	HasPrevPage bool  `json:"hasPrevPage"`
}

type PaginatedAnnouncements struct {
	Data []AnnouncementListItem `json:"data"`
	Meta PaginationMeta         `json:"meta"`
}
