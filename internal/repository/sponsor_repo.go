package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/sponsor"
	"strings"

	"gorm.io/gorm"
)

type SponsorRepository struct {
	db *gorm.DB
}

func NewSponsorRepository(db *gorm.DB) *SponsorRepository {
	return &SponsorRepository{db: db}
}

var sponsorSortColumns = map[string]string{
	"createdAt": "created_at",
	"amount":    "amount",
}

func buildSponsorOrder(q sponsor.ListQuery) string {
	column := "created_at"
	if q.Sort != nil {
		if c, ok := sponsorSortColumns[*q.Sort]; ok {
			column = c
		}
	}

	direction := "DESC"
	if q.Order != nil && strings.EqualFold(*q.Order, "asc") {
		direction = "ASC"
	}

	return column + " " + direction + ", id DESC"
}

func applySponsorFilters(db *gorm.DB, q sponsor.ListQuery) *gorm.DB {
	if q.Currency != nil {
		db = db.Where("currency = ?", *q.Currency)
	}

	if q.Tier != nil {
		db = db.Where("tier = ?", *q.Tier)
	}

	if q.Search != nil {
		like := "%" + *q.Search + "%"
		db = db.Where("name ILIKE ?", like)
	}

	return db
}

func (r *SponsorRepository) Create(s *domain.Sponsor) (*domain.Sponsor, error) {
	if err := r.db.Create(s).Error; err != nil {
		return nil, err
	}
	return s, nil
}

func (r *SponsorRepository) GetByID(id int64) (*domain.Sponsor, error) {
	var s domain.Sponsor
	err := r.db.First(&s, id).Error
	return &s, err
}

func (r *SponsorRepository) List(q sponsor.ListQuery) ([]domain.Sponsor, int64, error) {
	base := applySponsorFilters(r.db.Model(&domain.Sponsor{}), q)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit

	var items []domain.Sponsor

	err := applySponsorFilters(r.db, q).
		Order(buildSponsorOrder(q)).
		Offset(offset).
		Limit(q.Limit).
		Find(&items).Error

	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *SponsorRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Sponsor{}).Where("id = ?", id).Updates(updates).Error
}

func (r *SponsorRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Sponsor{}).Error
}
