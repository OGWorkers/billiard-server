package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/announcement"
	"strings"

	"gorm.io/gorm"
)

// Ключи в нижнем регистре: query-параметр нормализуется перед поиском.
var sortColumns = map[string]string{
	"createdat": "created_at",
	"price":     "price",
}

// effectivePriceSQL — единая «цена для сортировки и фильтра»: negotiable и NULL в price → 0 (данные в БД не меняются).
func effectivePriceSQL() string {
	return "(CASE WHEN price_type = 'negotiable' THEN 0::double precision ELSE COALESCE(price, 0::double precision) END)"
}

func buildOrder(q announcement.ListQuery) string {
	direction := "DESC"
	if q.Order != nil && strings.EqualFold(*q.Order, "asc") {
		direction = "ASC"
	}

	sortKey := "createdat"
	if q.Sort != nil {
		k := strings.ToLower(strings.TrimSpace(*q.Sort))
		if _, ok := sortColumns[k]; ok {
			sortKey = k
		}
	}

	switch sortKey {
	case "price":
		// ASC: эфф. 0 (договорные / пустая цена) в начале; DESC: в конце.
		return effectivePriceSQL() + " " + direction + ", id DESC"
	default:
		return sortColumns["createdat"] + " " + direction + ", id DESC"
	}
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
	if len(q.IDs) > 0 {
		db = db.Where("id IN ?", q.IDs)
	}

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
		db = db.Where(effectivePriceSQL()+" >= ?", *q.PriceMin)
	}

	if q.PriceMax != nil {
		db = db.Where(effectivePriceSQL()+" <= ?", *q.PriceMax)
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
	if q.StudentSkillLevel != nil {
		db = db.Where("student_skill_level = ?", *q.StudentSkillLevel)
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

	if q.TableFurnitureType != nil {
		db = db.Where("table_furniture_type = ?", *q.TableFurnitureType)
	}
	if q.AccessoryType != nil {
		db = db.Where("accessory_type = ?", *q.AccessoryType)
	}
	if q.FurnitureKind != nil {
		db = db.Where("furniture_kind = ?", *q.FurnitureKind)
	}

	if q.CueCut != nil {
		db = db.Where("cue_cut = ?", *q.CueCut)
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
