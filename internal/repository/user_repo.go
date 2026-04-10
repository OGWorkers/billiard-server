package repository

import (
	"billiard-server/internal/domain"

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

func (r *UserRepo) GetAll() ([]domain.User, error) {
	var users []domain.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *UserRepo) GetByID(id int64) (*domain.User, error) {
	var t domain.User
	err := r.db.Preload("Players").Preload("Matches").First(&t, id).Error
	return &t, err
}

func (r *UserRepo) GetByEmail(email string) (*domain.User, error) {
	var u domain.User
	err := r.db.Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *UserRepo) GetByPhone(phone string) (*domain.User, error) {
	var u domain.User
	err := r.db.Where("phone = ?", phone).First(&u).Error
	return &u, err
}
