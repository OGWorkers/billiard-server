package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/advertisement"
	"time"
)

func ToAdvertisementModel(req advertisement.CreateAdvertisementRequest, createdAt time.Time) *domain.Advertisement {
	isExternal := false
	if req.IsExternal != nil {
		isExternal = *req.IsExternal
	}

	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	return &domain.Advertisement{
		Title:      req.Title,
		Subtitle:   req.Subtitle,
		ImageURL:   req.ImageURL,
		Href:       req.Href,
		CTALabel:   req.CTALabel,
		IsExternal: isExternal,
		SortOrder:  sortOrder,
		CreatedAt:  createdAt,
		UpdatedAt:  createdAt,
	}
}

func ToAdvertisementResponse(a *domain.Advertisement) advertisement.AdvertisementResponse {
	return advertisement.AdvertisementResponse{
		ID:         a.ID,
		Title:      a.Title,
		Subtitle:   a.Subtitle,
		ImageURL:   a.ImageURL,
		Href:       a.Href,
		CTALabel:   a.CTALabel,
		IsExternal: a.IsExternal,
		SortOrder:  a.SortOrder,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}
