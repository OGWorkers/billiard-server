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
	err := r.db.Preload("User").First(&app, id).Error
	return &app, err
}

func (r *ApplicationRepository) UpdateStatus(id int64, status domain.AppStatus) error {
	return r.db.Model(&domain.ApplicationJuridical{}).Where("id = ?", id).Update("status", status).Error
}

func (r *ApplicationRepository) ListPending() ([]domain.ApplicationJuridical, error) {
	var apps []domain.ApplicationJuridical
	err := r.db.Preload("User").Where("status = ?", domain.AppStatusPending).Find(&apps).Error
	return apps, err
}
