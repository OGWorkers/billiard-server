package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/advertisement"

	"gorm.io/gorm"
)

type AdvertisementRepository struct {
	db *gorm.DB
}

func NewAdvertisementRepository(db *gorm.DB) *AdvertisementRepository {
	return &AdvertisementRepository{db: db}
}

func applyAdvertisementFilters(db *gorm.DB, q advertisement.ListQuery) *gorm.DB {
	if q.Search != nil {
		like := "%" + *q.Search + "%"
		db = db.Where("title ILIKE ? OR COALESCE(subtitle, '') ILIKE ?", like, like)
	}
	return db
}

func (r *AdvertisementRepository) Create(a *domain.Advertisement) (*domain.Advertisement, error) {
	if err := r.db.Create(a).Error; err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AdvertisementRepository) GetByID(id int64) (*domain.Advertisement, error) {
	var a domain.Advertisement
	err := r.db.First(&a, id).Error
	return &a, err
}

func (r *AdvertisementRepository) List(q advertisement.ListQuery) ([]domain.Advertisement, int64, error) {
	base := applyAdvertisementFilters(r.db.Model(&domain.Advertisement{}), q)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit

	var items []domain.Advertisement
	err := applyAdvertisementFilters(r.db, q).
		Order("sort_order ASC, created_at DESC, id DESC").
		Offset(offset).
		Limit(q.Limit).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *AdvertisementRepository) ListHomeBanners(limit int) ([]domain.Advertisement, error) {
	var items []domain.Advertisement
	err := r.db.
		Order("sort_order ASC, created_at DESC, id DESC").
		Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AdvertisementRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Advertisement{}).Where("id = ?", id).Updates(updates).Error
}

func (r *AdvertisementRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Advertisement{}).Error
}
