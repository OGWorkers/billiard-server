package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository/scopes"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PlayerStatsRepository struct {
	db *gorm.DB
}

func NewPlayerStatsRepository(db *gorm.DB) *PlayerStatsRepository {
	return &PlayerStatsRepository{db: db}
}

func (r *PlayerStatsRepository) GetOrCreate(userID, categoryID int64) (*domain.PlayerStats, error) {
	var rating domain.PlayerStats

	err := r.db.
		Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		First(&rating).Error

	if err == nil {
		return &rating, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	rating = domain.PlayerStats{
		UserID:           userID,
		RatingCategoryID: categoryID,
		Rating:           1000,
	}

	err = r.db.Create(&rating).Error
	return &rating, err
}

func (r *PlayerStatsRepository) UpsertRating(rt *domain.PlayerStats) error {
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

func (r *PlayerStatsRepository) GetTop(categoryID int64) ([]rating.RatingTopResponse, error) {
	var result []rating.RatingTopResponse

	err := r.db.
		Scopes(scopes.ScopeRatingLeaderboard(categoryID)).
		Order("rating DESC, u.id ASC").
		Scan(&result).Error

	return result, err
}

func (r *PlayerStatsRepository) GetByUserAndCategory(userID, categoryID int64) (*domain.PlayerStats, error) {
	var rating domain.PlayerStats

	err := r.db.Where("user_id = ? AND rating_category_id = ?", userID, categoryID).First(&rating).Error

	if err != nil {
		return nil, err
	}

	return &rating, nil
}

func (r *PlayerStatsRepository) UpdateValue(userID, categoryID int64, newValue int64) error {
	return r.db.
		Model(&domain.PlayerStats{}).
		Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		Update("value", newValue).Error
}
