package repository

import (
	"billiard-server/internal/domain"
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

func (r *UserRepository) GetTopByRating() ([]domain.User, error) {
	var users []domain.User
	err := r.db.Order("rating DESC").Find(&users).Error
	return users, err
}

func (r *UserRepository) GetByID(id int64) (*domain.User, error) {
	var t domain.User
	err := r.db.Preload("Clubs").First(&t, id).Error
	return &t, err
}

// Unduplicatable field checks

func (r *UserRepository) GetByEmail(email string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "email = ?", email)
}

func (r *UserRepository) GetByPhone(phone string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "phone = ?", phone)
}
