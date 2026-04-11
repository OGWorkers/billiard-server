package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/pkg/dbutil"

	"gorm.io/gorm"
)

type ClubRepo struct {
	db *gorm.DB
}

func NewClubRepository(db *gorm.DB) domain.ClubRepository {
	return &ClubRepo{db: db}
}

func (r *ClubRepo) Create(t *domain.Club) (*domain.Club, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *ClubRepo) GetAll() ([]domain.Club, error) {
	var users []domain.Club
	err := r.db.Preload("Managers").Find(&users).Error
	return users, err
}

func (r *ClubRepo) GetByID(id int64) (*domain.Club, error) {
	var t domain.Club
	err := r.db.Preload("Managers").First(&t, id).Error
	return &t, err
}

// Unduplicatable field checks

func (r *ClubRepo) GetByName(name string) (*domain.Club, error) {
	return dbutil.FirstPtr[domain.Club](r.db, "name = ?", name)
}
