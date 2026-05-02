package service

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/slug"
	"billiard-server/internal/repository"
	"time"

	"gorm.io/gorm"
)

type AnnouncementService struct {
	repo *repository.AnnouncementRepository
}

func NewAnnouncementService(r *repository.AnnouncementRepository) *AnnouncementService {
	return &AnnouncementService{repo: r}
}

func (s *AnnouncementService) Create(req *announcement.CreateAnnouncementRequest, sellerID int64) (*announcement.AnnouncementResponse, error) {
	if err := validateCreate(req); err != nil {
		return nil, err
	}

	model := mapper.ToAnnouncementModel(*req, sellerID, time.Now())

	var err error
	model.Slug, err = slug.EnsureUnique(model.Title, s.repo.IsSlugTaken)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.Create(model)
	if err != nil {
		return nil, err
	}

	if len(req.Images) > 0 {
		if err := s.repo.ReplaceImages(created.ID, req.Images); err != nil {
			return nil, err
		}
	}

	return s.GetByID(created.ID)
}

func (s *AnnouncementService) GetByID(id int64) (*announcement.AnnouncementResponse, error) {
	a, err := s.repo.GetByID(id)
	if err != nil {
		return nil, httpx.ErrNotFound("announcement")
	}

	res := mapper.ToAnnouncementResponse(a)
	return &res, nil
}

func (s *AnnouncementService) GetBySlug(slug string) (*announcement.AnnouncementResponse, error) {
	a, err := s.repo.GetBySlug(slug)
	if err != nil {
		return nil, httpx.ErrNotFound("announcement")
	}

	res := mapper.ToAnnouncementResponse(a)
	return &res, nil
}

func (s *AnnouncementService) List(q announcement.ListQuery) (*announcement.PaginatedAnnouncements, error) {
	normalizePagination(&q)

	items, total, err := s.repo.List(q)
	if err != nil {
		return nil, err
	}

	data := make([]announcement.AnnouncementListItem, 0, len(items))
	for i := range items {
		data = append(data, mapper.ToAnnouncementListItem(&items[i]))
	}

	totalPages := int(total) / q.Limit
	if int(total)%q.Limit != 0 {
		totalPages++
	}

	return &announcement.PaginatedAnnouncements{
		Data: data,
		Meta: announcement.PaginationMeta{
			Total:       total,
			Page:        q.Page,
			Limit:       q.Limit,
			TotalPages:  totalPages,
			HasNextPage: q.Page < totalPages,
			HasPrevPage: q.Page > 1,
		},
	}, nil
}

func (s *AnnouncementService) Update(id, userID int64, req announcement.UpdateAnnouncementRequest) (*announcement.AnnouncementResponse, error) {
	a, err := s.repo.GetByID(id)
	if err != nil {
		return nil, httpx.ErrNotFound("announcement")
	}

	if a.SellerID != userID {
		return nil, httpx.ErrForbidden()
	}

	updates := map[string]interface{}{}

	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.PriceType != nil {
		pt := domain.PriceType(*req.PriceType)
		if !domain.IsValidPriceType(pt) {
			return nil, httpx.ErrBadRequest("invalid priceType")
		}
		updates["price_type"] = pt
	}
	if req.Currency != nil {
		updates["currency"] = *req.Currency
	}
	if req.Category != nil {
		cat := domain.AnnouncementCategory(*req.Category)
		if !domain.IsValidAnnouncementCategory(cat) {
			return nil, httpx.ErrBadRequest("invalid category")
		}
		updates["category"] = cat
	}
	if req.Subcategory != nil {
		updates["subcategory"] = *req.Subcategory
	}
	if req.CountryCode != nil {
		updates["country_code"] = *req.CountryCode
	}
	if req.City != nil {
		updates["city"] = *req.City
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.WhatsAppPhone != nil {
		updates["whats_app_phone"] = *req.WhatsAppPhone
	}
	if req.Condition != nil {
		cond := domain.AnnouncementCondition(*req.Condition)
		if !domain.IsValidAnnouncementCondition(cond) {
			return nil, httpx.ErrBadRequest("invalid condition")
		}
		updates["condition"] = cond
	}

	if req.Category != nil || req.Subcategory != nil {
		category := a.Category
		subcategory := a.Subcategory
		if req.Category != nil {
			category = domain.AnnouncementCategory(*req.Category)
		}
		if req.Subcategory != nil {
			subcategory = *req.Subcategory
		}
		if !domain.IsValidSubcategory(category, subcategory) {
			return nil, httpx.ErrBadRequest("invalid subcategory for category")
		}
	}

	mapper.ApplyCharacteristicsUpdates(updates, req.Characteristics)

	if len(updates) == 0 && req.Images == nil {
		return nil, httpx.ErrBadRequest("nothing to update")
	}

	if len(updates) > 0 {
		updates["updated_at"] = gorm.Expr("NOW()")
		if err := s.repo.Update(id, updates); err != nil {
			return nil, err
		}
	}

	if req.Images != nil {
		if err := s.repo.ReplaceImages(id, req.Images); err != nil {
			return nil, err
		}
	}

	return s.GetByID(id)
}

func (s *AnnouncementService) UpdateStatus(id, userID int64, status string) error {
	a, err := s.repo.GetByID(id)
	if err != nil {
		return httpx.ErrNotFound("announcement")
	}

	if a.SellerID != userID {
		return httpx.ErrForbidden()
	}

	st := domain.AnnouncementStatus(status)
	if !domain.IsValidAnnouncementStatus(st) {
		return httpx.ErrBadRequest("invalid status")
	}

	return s.repo.UpdateStatus(id, st)
}

func (s *AnnouncementService) Delete(id, userID int64) error {
	a, err := s.repo.GetByID(id)
	if err != nil {
		return httpx.ErrNotFound("announcement")
	}

	if a.SellerID != userID {
		return httpx.ErrForbidden()
	}

	return s.repo.Delete(id)
}

func validateCreate(req *announcement.CreateAnnouncementRequest) error {
	priceType := domain.PriceType(req.PriceType)
	if !domain.IsValidPriceType(priceType) {
		return httpx.ErrBadRequest("invalid priceType")
	}

	if priceType != domain.PriceTypeNegotiable {
		if req.Price <= 0 {
			return httpx.ErrBadRequest("price is required")
		}
		if req.Currency == "" {
			return httpx.ErrBadRequest("currency is required")
		}
	}

	category := domain.AnnouncementCategory(req.Category)
	if !domain.IsValidAnnouncementCategory(category) {
		return httpx.ErrBadRequest("invalid category")
	}

	if !domain.IsValidSubcategory(category, req.Subcategory) {
		return httpx.ErrBadRequest("invalid subcategory for category")
	}

	if !domain.IsValidAnnouncementCondition(domain.AnnouncementCondition(req.Condition)) {
		return httpx.ErrBadRequest("invalid condition")
	}

	return nil
}

func normalizePagination(q *announcement.ListQuery) {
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
