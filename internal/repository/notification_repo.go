package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(userID int64, title, message string) error {
	return r.CreateTx(r.db, userID, title, message)
}

func (r *NotificationRepository) CreateTx(tx *gorm.DB, userID int64, title, message string) error {
	return tx.Create(&domain.Notification{
		UserID:  userID,
		Title:   title,
		Message: message,
	}).Error
}

func (r *NotificationRepository) ListByUser(userID int64) ([]domain.Notification, error) {
	var items []domain.Notification
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC, id DESC").Find(&items).Error
	return items, err
}

func (r *NotificationRepository) MarkAsRead(id int64) error {
	return r.db.Model(&domain.Notification{}).Where("id = ?", id).Update("is_read", true).Error
}

func (r *NotificationRepository) MarkAsReadTx(tx *gorm.DB, id int64) error {
	return tx.Model(&domain.Notification{}).Where("id = ?", id).Update("is_read", true).Error
}

func (r *NotificationRepository) GetByID(id int64) (*domain.Notification, error) {
	var item domain.Notification
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
