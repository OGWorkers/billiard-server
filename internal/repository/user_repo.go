package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/pkg/dbutil"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(t *domain.User) error {
	return r.db.Create(t).Error
}

func (r *UserRepo) GetTopByRating() ([]domain.User, error) {
	var users []domain.User
	err := r.db.Order("rating DESC").Find(&users).Error
	return users, err
}

func (r *UserRepo) GetByID(id int64) (*domain.User, error) {
	var t domain.User
	err := r.db.Preload("Clubs").First(&t, id).Error
	return &t, err
}

// Unduplicatable field checks

func (r *UserRepo) GetByEmail(email string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "email = ?", email)
}

func (r *UserRepo) GetByPhone(phone string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "phone = ?", phone)
}
