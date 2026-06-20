package service

import (
	"strings"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"billiard-server/internal/mapper"
	"billiard-server/internal/net/httpx"
	"billiard-server/internal/pkg/contact"
	"billiard-server/internal/pkg/slug"
	"billiard-server/internal/repository"
	"time"

	"gorm.io/gorm"
)

type AnnouncementService struct {
	repo             *repository.AnnouncementRepository
	subscriptionRepo *repository.SubscriptionRepository
}

func NewAnnouncementService(r *repository.AnnouncementRepository, subscriptionRepo *repository.SubscriptionRepository) *AnnouncementService {
	return &AnnouncementService{repo: r, subscriptionRepo: subscriptionRepo}
}

func (s *AnnouncementService) Create(req *announcement.CreateAnnouncementRequest, sellerID int64) (*announcement.AnnouncementResponse, error) {
	if err := requireActiveOrganizerSubscription(s.subscriptionRepo, sellerID); err != nil {
		return nil, err
	}

	announcement.NormalizeCreateCategoryFromAPI(req)
	applyUnifiedMaterial(req.Subcategory, req.Material, &req.Characteristics)
	stripEmptyCharacteristics(req)
	ensureConditionForCreate(req)

	if err := validateCreate(req); err != nil {
		return nil, err
	}

	if err := validateAnnouncementImages(req.Images); err != nil {
		return nil, err
	}

	if req.Characteristics != nil {
		if err := validateCharacteristicsForSubcategory(
			domain.AnnouncementCategory(req.Category),
			req.Subcategory,
			req.Characteristics,
		); err != nil {
			return nil, err
		}
		if err := normalizeStudentSkillLevelInPlace(req.Characteristics); err != nil {
			return nil, err
		}
	}

	if err := normalizeCueCompositionOnCharacteristics(req.Subcategory, req.Characteristics); err != nil {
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

	if err := requireActiveOrganizerSubscription(s.subscriptionRepo, userID); err != nil {
		return nil, err
	}

	announcement.NormalizeUpdateCategoryFromAPI(&req)

	effectiveSub := a.Subcategory
	if req.Subcategory != nil {
		effectiveSub = *req.Subcategory
	}
	applyUnifiedMaterial(effectiveSub, req.Material, &req.Characteristics)

	if err := validateUpdateDescriptionAndImages(&req); err != nil {
		return nil, err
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
			return nil, httpx.ErrBadRequest("Недопустимый тип цены")
		}
		updates["price_type"] = pt
	}
	if req.Currency != nil {
		updates["currency"] = *req.Currency
	}
	if req.Category != nil {
		cat := domain.AnnouncementCategory(*req.Category)
		if !domain.IsValidAnnouncementCategory(cat) {
			return nil, httpx.ErrBadRequest("Недопустимая категория")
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
	if req.Phone != nil || req.WhatsAppPhone != nil {
		phoneEff := a.Phone
		if req.Phone != nil {
			phoneEff = *req.Phone
		}
		wa := a.WhatsAppPhone
		if req.WhatsAppPhone != nil {
			wa = req.WhatsAppPhone
		}
		updates["whats_app_phone"] = contact.NormalizeWhatsAppForStorage(phoneEff, wa)
	}
	if req.Condition != nil {
		cond := domain.AnnouncementCondition(*req.Condition)
		if !domain.IsValidAnnouncementCondition(cond) {
			return nil, httpx.ErrBadRequest("Недопустимое состояние")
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
			return nil, httpx.ErrBadRequest("Недопустимая подкатегория для выбранной категории")
		}
	}

	catEffective := a.Category
	if req.Category != nil {
		catEffective = domain.AnnouncementCategory(*req.Category)
	}
	subEffective := a.Subcategory
	if req.Subcategory != nil {
		subEffective = *req.Subcategory
	}
	if characteristicsDTOAllNil(req.Characteristics) {
		req.Characteristics = nil
	}
	if req.Characteristics != nil {
		if err := validateCharacteristicsForSubcategory(catEffective, subEffective, req.Characteristics); err != nil {
			return nil, err
		}
		if err := normalizeStudentSkillLevelInPlace(req.Characteristics); err != nil {
			return nil, err
		}
		if err := normalizeCueCompositionOnCharacteristics(subEffective, req.Characteristics); err != nil {
			return nil, err
		}
	}

	mapper.ApplyCharacteristicsUpdates(updates, req.Characteristics)

	if len(updates) == 0 && req.Images == nil {
		return nil, httpx.ErrBadRequest("Нет данных для обновления")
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

	if err := requireActiveOrganizerSubscription(s.subscriptionRepo, userID); err != nil {
		return err
	}

	st := domain.AnnouncementStatus(status)
	if !domain.IsValidAnnouncementStatus(st) {
		return httpx.ErrBadRequest("Недопустимый статус")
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
		return httpx.ErrBadRequest("Недопустимый тип цены")
	}

	if priceType != domain.PriceTypeNegotiable {
		if req.Price <= 0 {
			return httpx.ErrBadRequest("Укажите цену")
		}
		if req.Currency == "" {
			return httpx.ErrBadRequest("Укажите валюту")
		}
	}

	category := domain.AnnouncementCategory(req.Category)
	if !domain.IsValidAnnouncementCategory(category) {
		return httpx.ErrBadRequest("Недопустимая категория")
	}

	if !domain.IsValidSubcategory(category, req.Subcategory) {
		return httpx.ErrBadRequest("Недопустимая подкатегория для выбранной категории")
	}

	if category == domain.AnnouncementCategoryEquipment {
		if !domain.IsValidAnnouncementCondition(domain.AnnouncementCondition(req.Condition)) {
			return httpx.ErrBadRequest("Недопустимое состояние")
		}
	}

	return nil
}

func ensureConditionForCreate(req *announcement.CreateAnnouncementRequest) {
	if domain.AnnouncementCategory(req.Category) != domain.AnnouncementCategoryService {
		return
	}
	if strings.TrimSpace(req.Condition) != "" {
		return
	}
	req.Condition = string(domain.AnnouncementConditionNew)
}

func validateAnnouncementImages(urls []string) error {
	if len(urls) > 5 {
		return httpx.ErrBadRequest("Можно загрузить не более 5 изображений")
	}
	return nil
}

func validateUpdateDescriptionAndImages(req *announcement.UpdateAnnouncementRequest) error {
	if req.Description != nil {
		t := strings.TrimSpace(*req.Description)
		if len(t) < 10 || len(t) > 5000 {
			return httpx.ErrBadRequest("Описание должно содержать от 10 до 5000 символов")
		}
	}
	if req.Images != nil && len(req.Images) > 5 {
		return httpx.ErrBadRequest("Можно загрузить не более 5 изображений")
	}
	return nil
}

func applyUnifiedMaterial(subcategory string, material *string, ch **announcement.CharacteristicsDTO) {
	if material == nil {
		return
	}
	m := strings.TrimSpace(*material)
	if m == "" {
		return
	}
	if *ch == nil {
		x := &announcement.CharacteristicsDTO{}
		*ch = x
	}
	c := *ch
	switch subcategory {
	case "balls":
		if c.BallMaterial == nil {
			c.BallMaterial = stringPtr(m)
		}
	case domain.SubcategoryTables:
		if c.TableMaterial == nil {
			c.TableMaterial = stringPtr(m)
		}
	case domain.SubcategoryCues:
		if c.CueMaterial == nil {
			c.CueMaterial = stringPtr(m)
		}
	}
}

func stringPtr(s string) *string {
	x := s
	return &x
}

func stripEmptyCharacteristics(req *announcement.CreateAnnouncementRequest) {
	if req.Characteristics == nil || !characteristicsDTOAllNil(req.Characteristics) {
		return
	}
	req.Characteristics = nil
}

func characteristicsDTOAllNil(d *announcement.CharacteristicsDTO) bool {
	if d == nil {
		return true
	}
	return d.Experience == nil && d.Qualification == nil && d.StudentSkillLevel == nil &&
		d.BallDiameter == nil && d.BallMaterial == nil && d.BallNumbering == nil && d.CueBallColor == nil &&
		d.TableManufacturer == nil && d.TableSize == nil && d.TableMaterial == nil && d.TableFurnitureType == nil && d.TableSlabThickness == nil &&
		d.AccessoryType == nil && d.FurnitureKind == nil &&
		d.CueCut == nil && d.CueMaterial == nil && d.CueComposition == nil && d.CueManufacturer == nil
}

func normalizeCueCompositionOnCharacteristics(subcategory string, ch *announcement.CharacteristicsDTO) error {
	if ch == nil || ch.CueComposition == nil {
		return nil
	}
	if subcategory != "cues" {
		return nil
	}
	canon, ok := domain.CanonicalCueComposition(*ch.CueComposition)
	if !ok {
		return httpx.ErrBadRequest("cueComposition должен быть: two_piece, three_piece, shortened, one_piece или four_piece")
	}
	ch.CueComposition = &canon
	return nil
}

func normalizePagination(q *announcement.ListQuery) {
	if len(q.IDs) > 0 {
		q.Page = 1
		if q.Limit < len(q.IDs) {
			q.Limit = len(q.IDs)
		}
		if q.Limit > 200 {
			q.Limit = 200
		}
		return
	}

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
