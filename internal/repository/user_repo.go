package repository

import (
	"billiard-server/internal/domain"
	domain_dto "billiard-server/internal/domain/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/pkg/dbutil"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(t *domain.User) error {
	return r.db.Create(t).Error
}

func (r *UserRepository) GetByID(id int64) (*domain.User, error) {
	var u domain.User

	err := r.db.
		Preload("Clubs").
		Preload("Stats").
		Preload("Stats.RatingCategory").
		Preload("Settings").
		First(&u, id).Error

	return &u, err
}

func (r *UserRepository) UpdateProfile(id int64, patch domain_dto.UserUpdatePatch) (domain.User, error) {
	var u domain.User

	err := r.db.Model(&domain.User{}).Where("id = ?", id).Updates(patch).Error

	if err != nil {
		return domain.User{}, err
	}

	err = r.db.First(&u, id).Error
	return u, err
}

func (r *UserRepository) UpdateSettings(
	userID int64,
	patch user_settings.UserSettingsUpdateRequest,
) (domain.UserSettings, error) {

	var settings domain.UserSettings

	if err := r.db.Where("user_id = ?", userID).First(&settings).Error; err != nil {
		return domain.UserSettings{}, err
	}

	err := r.db.Model(&domain.UserSettings{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"show_email":        patch.ShowEmail,
			"show_phone_number": patch.ShowPhoneNumber,
		}).Error

	if err != nil {
		return domain.UserSettings{}, err
	}

	err = r.db.Where("user_id = ?", userID).First(&settings).Error
	if err != nil {
		return domain.UserSettings{}, err
	}

	return settings, nil
}

func (r *UserRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.User{}).Where("id = ?", id).Updates(updates).Error
}

// Unduplicatable field checks

func (r *UserRepository) GetByEmail(email string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "email = ?", email)
}

func (r *UserRepository) GetByPhone(phone string) (*domain.User, error) {
	return dbutil.FirstPtr[domain.User](r.db, "phone = ?", phone)
}

func (r *UserRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.User{}).Count(&count).Error

	return count, err
}
