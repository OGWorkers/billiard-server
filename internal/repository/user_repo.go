package repository

import (
	"billiard-server/internal/domain"
	domain_dto "billiard-server/internal/domain/dto/user"
	"billiard-server/internal/pkg/dbutil"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(t *domain.User) error {
	return r.db.Create(t).Error
}

func (r *UserRepository) GetByID(id int64) (*domain.User, error) {
	var u domain.User

	err := r.db.
		Preload("Clubs").
		Preload("Stats").
		Preload("Stats.RatingCategory").
		First(&u, id).Error

	return &u, err
}

func (r *UserRepository) UpdateProfile(id int64, patch domain_dto.UserUpdatePatch) (domain.User, error) {
	var u domain.User

	err := r.db.Model(&domain.User{}).Where("id = ?", id).Updates(patch).Error

	if err != nil {
		return domain.User{}, err
	}

	err = r.db.First(&u, id).Error
	return u, err
}

func (r *UserRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.User{}).Where("id = ?", id).Updates(updates).Error
}

// Unduplicatable field checks

func (r *UserRepository) GetByEmail(email string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "email = ?", email)
}

func (r *UserRepository) GetByPhone(phone string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "phone = ?", phone)
}

func (r *UserRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.User{}).Count(&count).Error

	return count, err
}
