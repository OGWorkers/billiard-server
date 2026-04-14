package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository/scopes"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RatingRepository struct {
	db *gorm.DB
}

func NewRatingRepository(db *gorm.DB) *RatingRepository {
	return &RatingRepository{db: db}
}

func (r *RatingRepository) GetOrCreate(userID, categoryID int64) (*domain.Rating, error) {
	var rating domain.Rating

	err := r.db.
		Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		First(&rating).Error

	if err == nil {
		return &rating, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	rating = domain.Rating{
		UserID:           userID,
		RatingCategoryID: categoryID,
		Value:            1000,
	}

	err = r.db.Create(&rating).Error
	return &rating, err
}

func (r *RatingRepository) UpsertRating(rt *domain.Rating) error {
	return r.db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "rating_category_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
		}).
		Create(rt).Error
}

func (r *RatingRepository) GetTop(categoryID int64) ([]rating.RatingTopResponse, error) {
	var result []rating.RatingTopResponse

	err := r.db.
		Scopes(scopes.ScopeRatingLeaderboard(categoryID)).
		Order("rating DESC, u.id ASC").
		Scan(&result).Error

	return result, err
}

func (r *RatingRepository) GetByUserAndCategory(userID, categoryID int64) (*domain.Rating, error) {
	var rating domain.Rating

	err := r.db.Where("user_id = ? AND rating_category_id = ?", userID, categoryID).First(&rating).Error

	if err != nil {
		return nil, err
	}

	return &rating, nil
}

func (r *RatingRepository) UpdateValue(userID, categoryID int64, newValue int64) error {
	return r.db.
		Model(&domain.Rating{}).
		Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		Update("value", newValue).Error
}
