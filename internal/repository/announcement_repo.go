package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"strings"

	"gorm.io/gorm"
)

var sortColumns = map[string]string{
	"createdAt": "created_at",
	"price":     "price",
}

func buildOrder(q announcement.ListQuery) string {
	column := "created_at"
	if q.Sort != nil {
		if c, ok := sortColumns[*q.Sort]; ok {
			column = c
		}
	}

	direction := "DESC"
	if q.Order != nil && strings.EqualFold(*q.Order, "asc") {
		direction = "ASC"
	}

	return column + " " + direction + ", id DESC"
}

type AnnouncementRepository struct {
	db *gorm.DB
}

func NewAnnouncementRepository(db *gorm.DB) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

func (r *AnnouncementRepository) Create(a *domain.Announcement) (*domain.Announcement, error) {
	if err := r.db.Create(a).Error; err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AnnouncementRepository) GetByID(id int64) (*domain.Announcement, error) {
	var a domain.Announcement
	err := r.db.
		Preload("Seller").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		First(&a, id).Error
	return &a, err
}

func (r *AnnouncementRepository) GetBySlug(slug string) (*domain.Announcement, error) {
	var a domain.Announcement
	err := r.db.
		Preload("Seller").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		Where("slug = ?", slug).First(&a).Error
	return &a, err
}

func (r *AnnouncementRepository) IsSlugTaken(slug string) (bool, error) {
	var n int64
	err := r.db.Model(&domain.Announcement{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *AnnouncementRepository) List(q announcement.ListQuery) ([]domain.Announcement, int64, error) {
	base := r.db.Model(&domain.Announcement{})

	base = applyFilters(base, q)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit

	var items []domain.Announcement

	err := applyFilters(r.db, q).
		Preload("Seller").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("position ASC")
		}).
		Order(buildOrder(q)).
		Offset(offset).
		Limit(q.Limit).
		Find(&items).Error

	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *AnnouncementRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Announcement{}).Where("id = ?", id).Updates(updates).Error
}

func (r *AnnouncementRepository) UpdateStatus(id int64, status domain.AnnouncementStatus) error {
	return r.db.Model(&domain.Announcement{}).Where("id = ?", id).Update("status", status).Error
}

func (r *AnnouncementRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Announcement{}).Error
}

func (r *AnnouncementRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.Announcement{}).Count(&count).Error

	return count, err
}

func (r *AnnouncementRepository) CountByStatus(s domain.AnnouncementStatus) (int64, error) {
	var count int64

	err := r.db.Model(&domain.Announcement{}).Where("status = ?", s).Count(&count).Error

	return count, err
}

func (r *AnnouncementRepository) ReplaceImages(announcementID int64, urls []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("announcement_id = ?", announcementID).
			Delete(&domain.AnnouncementImage{}).Error; err != nil {
			return err
		}

		if len(urls) == 0 {
			return nil
		}

		images := make([]domain.AnnouncementImage, 0, len(urls))
		for i, url := range urls {
			images = append(images, domain.AnnouncementImage{
				AnnouncementID: announcementID,
				URL:            url,
				Position:       i,
			})
		}

		return tx.Create(&images).Error
	})
}

func applyFilters(db *gorm.DB, q announcement.ListQuery) *gorm.DB {
	if q.SellerID != nil {
		db = db.Where("seller_id = ?", *q.SellerID)
	}

	if q.Category != nil {
		db = db.Where("category = ?", *q.Category)
	}

	if q.Subcategory != nil {
		db = db.Where("subcategory = ?", *q.Subcategory)
	}

	if q.Status != nil {
		db = db.Where("status = ?", *q.Status)
	}

	if q.Condition != nil {
		db = db.Where("condition = ?", *q.Condition)
	}

	if q.PriceType != nil {
		db = db.Where("price_type = ?", *q.PriceType)
	}

	if q.CountryCode != nil {
		db = db.Where("LOWER(country_code) = LOWER(?)", *q.CountryCode)
	}

	if q.City != nil {
		db = db.Where("LOWER(city) = LOWER(?)", *q.City)
	}

	if q.PriceMin != nil {
		db = db.Where("price >= ?", *q.PriceMin)
	}

	if q.PriceMax != nil {
		db = db.Where("price <= ?", *q.PriceMax)
	}

	if q.Search != nil {
		like := "%" + *q.Search + "%"
		db = db.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}

	if q.Experience != nil {
		db = db.Where("experience = ?", *q.Experience)
	}
	if q.Qualification != nil {
		db = db.Where("qualification = ?", *q.Qualification)
	}
	if q.ActionType != nil {
		db = db.Where("action_type = ?", *q.ActionType)
	}

	if q.BallDiameter != nil {
		db = db.Where("ball_diameter = ?", *q.BallDiameter)
	}
	if q.BallMaterial != nil {
		db = db.Where("ball_material = ?", *q.BallMaterial)
	}
	if q.BallNumbering != nil {
		db = db.Where("ball_numbering = ?", *q.BallNumbering)
	}
	if q.CueBallColor != nil {
		db = db.Where("cue_ball_color = ?", *q.CueBallColor)
	}

	if q.TableManufacturer != nil {
		db = db.Where("table_manufacturer = ?", *q.TableManufacturer)
	}
	if q.TableSize != nil {
		db = db.Where("table_size = ?", *q.TableSize)
	}
	if q.TableMaterial != nil {
		db = db.Where("table_material = ?", *q.TableMaterial)
	}
	if q.TableSlabThickness != nil {
		db = db.Where("table_slab_thickness = ?", *q.TableSlabThickness)
	}

	if q.CueView != nil {
		db = db.Where("cue_view = ?", *q.CueView)
	}
	if q.CueTrimming != nil {
		db = db.Where("cue_trimming = ?", *q.CueTrimming)
	}
	if q.CueMaterial != nil {
		db = db.Where("cue_material = ?", *q.CueMaterial)
	}
	if q.CueComposition != nil {
		db = db.Where("cue_composition = ?", *q.CueComposition)
	}
	if q.CueManufacturer != nil {
		db = db.Where("cue_manufacturer = ?", *q.CueManufacturer)
	}

	return db
}
