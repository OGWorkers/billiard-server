package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type SiteContactRepository struct {
	db *gorm.DB
}

func NewSiteContactRepository(db *gorm.DB) *SiteContactRepository {
	return &SiteContactRepository{db: db}
}

func (r *SiteContactRepository) Get() (*domain.SiteContactSettings, error) {
	var settings domain.SiteContactSettings

	err := r.db.First(&settings, domain.SiteContactSettingsID).Error
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (r *SiteContactRepository) Update(updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	updates["updated_at"] = gorm.Expr("NOW()")

	return r.db.Model(&domain.SiteContactSettings{}).
		Where("id = ?", domain.SiteContactSettingsID).
		Updates(updates).Error
}
