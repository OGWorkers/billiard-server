package advertisement

type CreateAdvertisementRequest struct {
	Title    string  `json:"title" binding:"required,min=2"`
	Subtitle *string `json:"subtitle,omitempty"`

	ImageURL string `json:"imageUrl" binding:"required"`
	Href     string `json:"href" binding:"required"`

	CTALabel *string `json:"ctaLabel,omitempty"`

	IsExternal *bool `json:"isExternal,omitempty"`
	SortOrder  *int  `json:"sortOrder,omitempty"`
}
