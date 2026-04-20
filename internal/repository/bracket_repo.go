package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type BracketRepository struct {
	db *gorm.DB
}

func NewBracketRepository(db *gorm.DB) *BracketRepository {
	return &BracketRepository{db: db}
}

func (r *BracketRepository) CreateBracket(b *domain.Bracket) (int64, error) {
	if err := r.db.Create(b).Error; err != nil {
		return 0, err
	}
	return b.ID, nil
}

func (r *BracketRepository) GetByID(id int64) (*domain.Bracket, error) {
	var t domain.Bracket
	err := r.db.First(&t, id).Error
	return &t, err
}

func (r *BracketRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Bracket{}).Where("id = ?", id).Updates(updates).Error
}

func (r *BracketRepository) GetBracketById(id int64) (*domain.Bracket, error) {
	var bracket domain.Bracket

	err := r.db.Where("id = ?", id).First(&bracket).Error

	if err != nil {
		return nil, err
	}

	return &bracket, nil
}
