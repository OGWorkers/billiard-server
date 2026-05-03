package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type ApplicationRepository struct {
	db *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Create(app *domain.ApplicationJuridical) error {
	return r.db.Create(app).Error
}

func (r *ApplicationRepository) GetByID(id int64) (*domain.ApplicationJuridical, error) {
	var app domain.ApplicationJuridical
	err := r.db.Preload("User").Preload("Club").First(&app, id).Error
	return &app, err
}

func (r *ApplicationRepository) UpdateStatusTx(tx *gorm.DB, id int64, status domain.AppStatus) error {
	return tx.Model(&domain.ApplicationJuridical{}).Where("id = ?", id).Update("status", status).Error
}

func (r *ApplicationRepository) List(status string, page, limit int) ([]domain.ApplicationJuridical, int64, error) {
	q := r.db.Model(&domain.ApplicationJuridical{})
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
	var apps []domain.ApplicationJuridical
	err := find.Order("id DESC").Offset(offset).Limit(limit).Find(&apps).Error
	return apps, total, err
}

func (r *ApplicationRepository) CountApplications(status string) (int64, error) {
	q := r.db.Model(&domain.ApplicationJuridical{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var n int64
	err := q.Count(&n).Error
	return n, err
}

// CancelPendingApplicationForUser — переводит единственную pending-заявку пользователя в cancelled.
func (r *ApplicationRepository) CancelPendingApplicationForUser(userID int64) error {
	res := r.db.Model(&domain.ApplicationJuridical{}).
		Where("user_id = ? AND status = ?", userID, domain.AppStatusPending).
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

func (r *ApplicationRepository) HasPendingByUser(userID int64) (bool, error) {
	var count int64
	err := r.db.Model(&domain.ApplicationJuridical{}).
		Where("user_id = ? AND status = ?", userID, domain.AppStatusPending).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ApplicationRepository) UpdateStatusWithComment(id int64, status domain.AppStatus, comment string) error {
	return r.UpdateStatusWithCommentTx(r.db, id, status, comment)
}

func (r *ApplicationRepository) UpdateStatusWithCommentTx(tx *gorm.DB, id int64, status domain.AppStatus, comment string) error {
	return tx.Model(&domain.ApplicationJuridical{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        status,
			"admin_comment": comment,
		}).Error
}
