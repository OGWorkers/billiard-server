package repository

import (
	"time"

	"billiard-server/internal/domain"
	"billiard-server/internal/dto/rating"
	"billiard-server/internal/repository/scopes"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RecentRatingDeltaWindow — скользящее окно для суммы дельт и «жизни» индикатора на клиенте.
var RecentRatingDeltaWindow = 24 * time.Hour

// RatingRecentAggregate — сумма дельт за окно и время последнего события в этом окне.
type RatingRecentAggregate struct {
	SumDelta     int64
	LastChangeAt time.Time
}

type TournamentStatsDelta struct {
	RatingDelta  int64
	MatchesDelta int64
	WinsDelta    int64
	LossesDelta  int64
	FirstDelta   int64
	SecondDelta  int64
	ThirdDelta   int64
}

type PlayerStatsRepository struct {
	db *gorm.DB
}

func NewPlayerStatsRepository(db *gorm.DB) *PlayerStatsRepository {
	return &PlayerStatsRepository{db: db}
}

func (r *PlayerStatsRepository) Get(userID, categoryID int64) (*domain.PlayerStats, error) {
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

	return &rating, err
}

func (r *PlayerStatsRepository) UpsertRating(rt *domain.PlayerStats) error {
	return r.db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "rating_category_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{"rating", "updated_at"}),
		}).
		Create(rt).Error
}

func (r *PlayerStatsRepository) EnsureStatsRowTx(tx *gorm.DB, userID, categoryID int64) error {
	var s domain.PlayerStats
	err := tx.Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		FirstOrCreate(&s, domain.PlayerStats{
			UserID:           userID,
			RatingCategoryID: categoryID,
			Rating:           0,
		}).Error
	return err
}

func (r *PlayerStatsRepository) ApplyTournamentDeltaTx(tx *gorm.DB, userID, categoryID int64, d TournamentStatsDelta) error {
	if err := r.EnsureStatsRowTx(tx, userID, categoryID); err != nil {
		return err
	}
	if err := tx.Model(&domain.PlayerStats{}).
		Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		Updates(map[string]interface{}{
			"rating":         gorm.Expr("rating + ?", d.RatingDelta),
			"matches_played": gorm.Expr("matches_played + ?", d.MatchesDelta),
			"wins":           gorm.Expr("wins + ?", d.WinsDelta),
			"losses":         gorm.Expr("losses + ?", d.LossesDelta),
			"first_places":   gorm.Expr("first_places + ?", d.FirstDelta),
			"second_places":  gorm.Expr("second_places + ?", d.SecondDelta),
			"third_places":   gorm.Expr("third_places + ?", d.ThirdDelta),
		}).Error; err != nil {
		return err
	}
	return r.insertRatingChangeTx(tx, userID, categoryID, d.RatingDelta)
}

func (r *PlayerStatsRepository) insertRatingChangeTx(tx *gorm.DB, userID, categoryID, delta int64) error {
	if delta == 0 {
		return nil
	}
	ev := domain.RatingChangeEvent{
		UserID:           userID,
		RatingCategoryID: categoryID,
		Delta:            delta,
		CreatedAt:        time.Now().UTC(),
	}
	return tx.Create(&ev).Error
}

func (r *PlayerStatsRepository) GetTop(categoryID int64, limit, offset int) ([]rating.RatingTopResponse, int64, error) {
	var total int64
	if err := r.db.
		Table("users u").
		Joins("INNER JOIN player_stats ps ON ps.user_id = u.id AND ps.rating_category_id = ?", categoryID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	db := r.db.Scopes(scopes.ScopeRatingLeaderboard(categoryID)).
		Order("ps.rating DESC, u.id ASC")
	if limit > 0 {
		db = db.Limit(limit)
	}
	if offset > 0 {
		db = db.Offset(offset)
	}

	var result []rating.RatingTopResponse
	if err := db.Scan(&result).Error; err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func (r *PlayerStatsRepository) FirstOrCreate(userID, categoryID int64) (*domain.PlayerStats, error) {
	var s domain.PlayerStats
	err := r.db.Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
		FirstOrCreate(&s, domain.PlayerStats{
			UserID:           userID,
			RatingCategoryID: categoryID,
			Rating:           0,
		}).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *PlayerStatsRepository) AddRatingDelta(userID, categoryID, delta int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := r.EnsureStatsRowTx(tx, userID, categoryID); err != nil {
			return err
		}
		if err := tx.Model(&domain.PlayerStats{}).
			Where("user_id = ? AND rating_category_id = ?", userID, categoryID).
			Update("rating", gorm.Expr("rating + ?", delta)).Error; err != nil {
			return err
		}
		return r.insertRatingChangeTx(tx, userID, categoryID, delta)
	})
}

func (r *PlayerStatsRepository) GetRecentRatingAggregates(categoryID int64, userIDs []int64) (map[int64]RatingRecentAggregate, error) {
	out := make(map[int64]RatingRecentAggregate)
	if len(userIDs) == 0 {
		return out, nil
	}
	since := time.Now().UTC().Add(-RecentRatingDeltaWindow)
	var rows []struct {
		UserID       int64     `gorm:"column:user_id"`
		SumDelta     int64     `gorm:"column:sum_delta"`
		LastChangeAt time.Time `gorm:"column:last_change_at"`
	}
	err := r.db.Model(&domain.RatingChangeEvent{}).
		Select("user_id, SUM(delta) AS sum_delta, MAX(created_at) AS last_change_at").
		Where("rating_category_id = ? AND created_at >= ? AND user_id IN ?", categoryID, since, userIDs).
		Group("user_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = RatingRecentAggregate{SumDelta: row.SumDelta, LastChangeAt: row.LastChangeAt}
	}
	return out, nil
}

func (r *PlayerStatsRepository) GetRecentRatingAggregatesForUser(userID int64, categoryIDs []int64) (map[int64]RatingRecentAggregate, error) {
	out := make(map[int64]RatingRecentAggregate)
	if len(categoryIDs) == 0 {
		return out, nil
	}
	since := time.Now().UTC().Add(-RecentRatingDeltaWindow)
	var rows []struct {
		RatingCategoryID int64     `gorm:"column:rating_category_id"`
		SumDelta         int64     `gorm:"column:sum_delta"`
		LastChangeAt     time.Time `gorm:"column:last_change_at"`
	}
	err := r.db.Model(&domain.RatingChangeEvent{}).
		Select("rating_category_id, SUM(delta) AS sum_delta, MAX(created_at) AS last_change_at").
		Where("user_id = ? AND rating_category_id IN ? AND created_at >= ?", userID, categoryIDs, since).
		Group("rating_category_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.RatingCategoryID] = RatingRecentAggregate{
			SumDelta:     row.SumDelta,
			LastChangeAt: row.LastChangeAt,
		}
	}
	return out, nil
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
		Update("rating", newValue).Error
}
