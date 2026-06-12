package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/sponsor"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"time"

	"gorm.io/gorm"
)

type SponsorService struct {
	repo *repository.SponsorRepository
}

func NewSponsorService(r *repository.SponsorRepository) *SponsorService {
	return &SponsorService{repo: r}
}

func (s *SponsorService) Create(req *sponsor.CreateSponsorRequest) (*sponsor.SponsorResponse, error) {
	if !domain.IsValidSponsorCurrency(domain.SponsorCurrency(req.Currency)) {
		return nil, httpx.ErrBadRequest("Недопустимая валюта")
	}

	if req.Tier != nil && !domain.IsValidSponsorTier(domain.SponsorTier(*req.Tier)) {
		return nil, httpx.ErrBadRequest("Недопустимый уровень спонсорства")
	}

	model := mapper.ToSponsorModel(*req, time.Now())

	created, err := s.repo.Create(model)
	if err != nil {
		return nil, err
	}

	res := mapper.ToSponsorResponse(created)
	return &res, nil
}

func (s *SponsorService) GetByID(id int64) (*sponsor.SponsorResponse, error) {
	sp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, httpx.ErrNotFound("sponsor")
	}

	res := mapper.ToSponsorResponse(sp)
	return &res, nil
}

func (s *SponsorService) List(q sponsor.ListQuery) (*sponsor.PaginatedSponsors, error) {
	normalizeSponsorPagination(&q)

	items, total, err := s.repo.List(q)
	if err != nil {
		return nil, err
	}

	data := make([]sponsor.SponsorResponse, 0, len(items))
	for i := range items {
		data = append(data, mapper.ToSponsorResponse(&items[i]))
	}

	totalPages := int(total) / q.Limit
	if int(total)%q.Limit != 0 {
		totalPages++
	}

	return &sponsor.PaginatedSponsors{
		Data: data,
		Meta: sponsor.PaginationMeta{
			Total:       total,
			Page:        q.Page,
			Limit:       q.Limit,
			TotalPages:  totalPages,
			HasNextPage: q.Page < totalPages,
			HasPrevPage: q.Page > 1,
		},
	}, nil
}

func (s *SponsorService) Update(id int64, req sponsor.UpdateSponsorRequest) (*sponsor.SponsorResponse, error) {
	if _, err := s.repo.GetByID(id); err != nil {
		return nil, httpx.ErrNotFound("sponsor")
	}

	updates := map[string]interface{}{}

	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Amount != nil {
		updates["amount"] = *req.Amount
	}
	if req.Currency != nil {
		cur := domain.SponsorCurrency(*req.Currency)
		if !domain.IsValidSponsorCurrency(cur) {
			return nil, httpx.ErrBadRequest("Недопустимая валюта")
		}
		updates["currency"] = cur
	}
	if req.Tier != nil {
		tier := domain.SponsorTier(*req.Tier)
		if !domain.IsValidSponsorTier(tier) {
			return nil, httpx.ErrBadRequest("Недопустимый уровень спонсорства")
		}
		updates["tier"] = tier
	}

	if len(updates) == 0 {
		return nil, httpx.ErrBadRequest("Нет данных для обновления")
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	if err := s.repo.Update(id, updates); err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *SponsorService) Delete(id int64) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return httpx.ErrNotFound("sponsor")
	}

	return s.repo.Delete(id)
}

func normalizeSponsorPagination(q *sponsor.ListQuery) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 {
		q.Limit = 20
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
}
