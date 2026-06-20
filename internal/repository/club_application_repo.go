package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type ClubApplicationRepository struct {
	db *gorm.DB
}

func NewClubApplicationRepository(db *gorm.DB) *ClubApplicationRepository {
	return &ClubApplicationRepository{db: db}
}

func (r *ClubApplicationRepository) Create(app *domain.ApplicationClub) error {
	return r.db.Create(app).Error
}

func (r *ClubApplicationRepository) GetByID(id int64) (*domain.ApplicationClub, error) {
	var app domain.ApplicationClub
	err := r.db.Preload("User").Preload("Club").First(&app, id).Error
	return &app, err
}

func (r *ClubApplicationRepository) GetLatestByUserID(userID int64) (*domain.ApplicationClub, error) {
	var app domain.ApplicationClub
	err := r.db.Preload("Club").
		Where("user_id = ?", userID).
		Order("id DESC").
		First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *ClubApplicationRepository) HasActiveByUser(userID int64) (bool, error) {
	var count int64
	err := r.db.Model(&domain.ApplicationClub{}).
		Where("user_id = ? AND status = ?", userID, domain.AppStatusPendingReview).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ClubApplicationRepository) List(status string, page, limit int) ([]domain.ApplicationClub, int64, error) {
	q := r.db.Model(&domain.ApplicationClub{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	find := r.db.Preload("User").Preload("Club")
	if status != "" {
		find = find.Where("status = ?", status)
	}
	var apps []domain.ApplicationClub
	err := find.Order("id DESC").Offset(offset).Limit(limit).Find(&apps).Error
	return apps, total, err
}

func (r *ClubApplicationRepository) CancelPendingForUser(userID int64) error {
	res := r.db.Model(&domain.ApplicationClub{}).
		Where("user_id = ? AND status = ?", userID, domain.AppStatusPendingReview).
		Updates(map[string]interface{}{
			"status":     domain.AppStatusCancelled,
			"updated_at": gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *ClubApplicationRepository) UpdateStatusWithCommentTx(tx *gorm.DB, id int64, status domain.AppStatus, comment string, clubID *int64) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if comment != "" {
		updates["admin_comment"] = comment
	}
	if clubID != nil {
		updates["club_id"] = *clubID
	}
	return tx.Model(&domain.ApplicationClub{}).Where("id = ?", id).Updates(updates).Error
}
