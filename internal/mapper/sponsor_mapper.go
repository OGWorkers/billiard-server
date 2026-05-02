package mapper

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/sponsor"
	"time"
)

func ToSponsorModel(req sponsor.CreateSponsorRequest, createdAt time.Time) *domain.Sponsor {
	tier := domain.SponsorTierRegular
	if req.Tier != nil {
		tier = domain.SponsorTier(*req.Tier)
	}

	return &domain.Sponsor{
		Name:      req.Name,
		Amount:    req.Amount,
		Currency:  domain.SponsorCurrency(req.Currency),
		Tier:      tier,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}
}

func ToSponsorResponse(s *domain.Sponsor) sponsor.SponsorResponse {
	tier := s.Tier
	if tier == "" {
		tier = domain.SponsorTierRegular
	}

	return sponsor.SponsorResponse{
		ID:        s.ID,
		Name:      s.Name,
		Amount:    s.Amount,
		Currency:  string(s.Currency),
		Tier:      string(tier),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
