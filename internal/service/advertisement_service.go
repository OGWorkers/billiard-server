package service

import (
	"billiard-server/internal/dto/advertisement"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/repository"
	"time"

	"gorm.io/gorm"
)

const homeBannersDefaultLimit = 5
const homeBannersMaxLimit = 5

type AdvertisementService struct {
	repo *repository.AdvertisementRepository
}

func NewAdvertisementService(r *repository.AdvertisementRepository) *AdvertisementService {
	return &AdvertisementService{repo: r}
}

func (s *AdvertisementService) Create(req *advertisement.CreateAdvertisementRequest) (*advertisement.AdvertisementResponse, error) {
	model := mapper.ToAdvertisementModel(*req, time.Now())

	created, err := s.repo.Create(model)
	if err != nil {
		return nil, err
	}

	res := mapper.ToAdvertisementResponse(created)
	return &res, nil
}

func (s *AdvertisementService) GetByID(id int64) (*advertisement.AdvertisementResponse, error) {
	a, err := s.repo.GetByID(id)
	if err != nil {
		return nil, httpx.ErrNotFound("advertisement")
	}

	res := mapper.ToAdvertisementResponse(a)
	return &res, nil
}

func (s *AdvertisementService) List(q advertisement.ListQuery) (*advertisement.PaginatedAdvertisements, error) {
	normalizeAdvertisementPagination(&q)

	items, total, err := s.repo.List(q)
	if err != nil {
		return nil, err
	}

	data := make([]advertisement.AdvertisementResponse, 0, len(items))
	for i := range items {
		data = append(data, mapper.ToAdvertisementResponse(&items[i]))
	}

	totalPages := int(total) / q.Limit
	if int(total)%q.Limit != 0 {
		totalPages++
	}

	return &advertisement.PaginatedAdvertisements{
		Data: data,
		Meta: advertisement.PaginationMeta{
			Total:       total,
			Page:        q.Page,
			Limit:       q.Limit,
			TotalPages:  totalPages,
			HasNextPage: q.Page < totalPages,
			HasPrevPage: q.Page > 1,
		},
	}, nil
}

func (s *AdvertisementService) ListHomeBanners(limit int) ([]advertisement.AdvertisementResponse, error) {
	if limit < 1 {
		limit = homeBannersDefaultLimit
	}
	if limit > homeBannersMaxLimit {
		limit = homeBannersMaxLimit
	}

	items, err := s.repo.ListHomeBanners(limit)
	if err != nil {
		return nil, err
	}

	data := make([]advertisement.AdvertisementResponse, 0, len(items))
	for i := range items {
		data = append(data, mapper.ToAdvertisementResponse(&items[i]))
	}

	return data, nil
}

func (s *AdvertisementService) Update(id int64, req advertisement.UpdateAdvertisementRequest) (*advertisement.AdvertisementResponse, error) {
	if _, err := s.repo.GetByID(id); err != nil {
		return nil, httpx.ErrNotFound("advertisement")
	}

	updates := map[string]interface{}{}

	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Subtitle != nil {
		updates["subtitle"] = *req.Subtitle
	}
	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}
	if req.Href != nil {
		updates["href"] = *req.Href
	}
	if req.CTALabel != nil {
		updates["cta_label"] = *req.CTALabel
	}
	if req.IsExternal != nil {
		updates["is_external"] = *req.IsExternal
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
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

func (s *AdvertisementService) Delete(id int64) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return httpx.ErrNotFound("advertisement")
	}

	return s.repo.Delete(id)
}

func normalizeAdvertisementPagination(q *advertisement.ListQuery) {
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
