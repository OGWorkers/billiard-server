package advertisement

type UpdateAdvertisementRequest struct {
	Title    *string `json:"title,omitempty" binding:"omitempty,min=2"`
	Subtitle *string `json:"subtitle,omitempty"`

	ImageURL *string `json:"imageUrl,omitempty"`
	Href     *string `json:"href,omitempty"`

	CTALabel *string `json:"ctaLabel,omitempty"`

	IsExternal *bool `json:"isExternal,omitempty"`
	SortOrder  *int  `json:"sortOrder,omitempty"`
}
