package advertisement

import "time"

type AdvertisementResponse struct {
	ID int64 `json:"id"`

	Title    string  `json:"title"`
	Subtitle *string `json:"subtitle,omitempty"`

	ImageURL string `json:"imageUrl"`
	Href     string `json:"href"`

	CTALabel *string `json:"ctaLabel,omitempty"`

	IsExternal bool `json:"isExternal"`
	SortOrder  int  `json:"sortOrder"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
