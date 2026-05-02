package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/pkg/dbutil"
	"billiard-server/internal/repository/scopes"

	"gorm.io/gorm"
)

type ClubRepository struct {
	db *gorm.DB
}

func NewClubRepository(db *gorm.DB) *ClubRepository {
	return &ClubRepository{db: db}
}

func (r *ClubRepository) Create(t *domain.Club) (*domain.Club, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *ClubRepository) GetAll(managerID *int64, country, city *string, limit *int, byActivity bool) ([]domain.Club, error) {
	var clubs []domain.Club

	db := r.db.
		Model(&domain.Club{})

	if managerID != nil {
		db = db.Scopes(scopes.ByManager(*managerID))
	}

	if country != nil {
		db = db.Where("LOWER(country) = LOWER(?)", *country)
	}

	if city != nil {
		db = db.Where("LOWER(city) = LOWER(?)", *city)
	}

	db = db.Preload("Managers")

	if byActivity {
		db = db.
			Select("clubs.*").
			Joins("LEFT JOIN tournaments ON tournaments.club_id = clubs.id").
			Group("clubs.id").
			Order("COUNT(tournaments.id) DESC, clubs.created_at DESC, clubs.id DESC")
	} else {
		db = db.Order("clubs.created_at DESC, clubs.id DESC")
	}

	if limit != nil && *limit > 0 {
		db = db.Limit(*limit)
	}

	if err := db.Find(&clubs).Error; err != nil {
		return nil, err
	}

	return clubs, nil
}

func (r *ClubRepository) GetByID(id int64) (*domain.Club, error) {
	var t domain.Club
	err := r.db.Preload("Managers").First(&t, id).Error
	return &t, err
}

func (r *ClubRepository) GetBySlug(slug string) (*domain.Club, error) {
	var t domain.Club
	err := r.db.Preload("Managers").Where("slug = ?", slug).First(&t).Error
	return &t, err
}

func (r *ClubRepository) IsSlugTaken(slug string) (bool, error) {
	var n int64
	err := r.db.Model(&domain.Club{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *ClubRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Club{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ClubRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Club{}).Error
}

func (r *ClubRepository) AddManager(clubID int64, userID int64) error {
	var club domain.Club

	if err := r.db.First(&club, clubID).Error; err != nil {
		return err
	}

	manager := domain.User{ID: userID}

	return r.db.Model(&club).Association("Managers").Append(&manager)
}

func (r *ClubRepository) RemoveManager(clubID int64, userID int64) error {
	var club domain.Club

	if err := r.db.First(&club, clubID).Error; err != nil {
		return err
	}

	manager := domain.User{ID: userID}

	return r.db.Model(&club).Association("Managers").Delete(&manager)
}

func (r *ClubRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.Club{}).Count(&count).Error

	return count, err
}

func (r *ClubRepository) CountWithTournaments() (int64, error) {
	var count int64

	err := r.db.Model(&domain.Club{}).
		Where("EXISTS (SELECT 1 FROM tournaments WHERE tournaments.club_id = clubs.id)").
		Count(&count).Error

	return count, err
}

// Unduplicatable field checks

func (r *ClubRepository) GetByName(name string) (*domain.Club, error) {
	return dbutil.FirstPtr[domain.Club](r.db, "name = ?", name)
}

// ExistsSameNormalizedNameAndAddress — дубликат по названию и адресу (без учёта регистра и краевых пробелов).
func (r *ClubRepository) ExistsSameNormalizedNameAndAddress(name, address string) (bool, error) {
	var n int64
	err := r.db.Model(&domain.Club{}).
		Where("LOWER(TRIM(name)) = LOWER(TRIM(?)) AND LOWER(TRIM(address)) = LOWER(TRIM(?))", name, address).
		Count(&n).Error
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ListWithCoordinates — клубы с заданными координатами (для карты).
func (r *ClubRepository) ListWithCoordinates() ([]domain.Club, error) {
	var clubs []domain.Club
	err := r.db.Model(&domain.Club{}).
		Select("id", "name", "latitude", "longitude").
		Where("latitude IS NOT NULL AND longitude IS NOT NULL").
		Order("id ASC").
		Find(&clubs).Error
	return clubs, err
}
