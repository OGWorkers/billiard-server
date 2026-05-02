package repository

import (
	"billiard-server/internal/domain"
	domain_dto "billiard-server/internal/domain/dto/user"
	"billiard-server/internal/dto/user_settings"
	"billiard-server/internal/pkg/dbutil"
	"strings"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(tx *gorm.DB, u *domain.User) (*domain.User, error) {
	if err := tx.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) GetByID(id int64) (*domain.User, error) {
	var u domain.User
	rankedStats := r.db.
		Table("player_stats").
		Select(`
			player_stats.*,
			RANK() OVER (
				PARTITION BY player_stats.rating_category_id
				ORDER BY player_stats.rating DESC, player_stats.user_id ASC
			) AS rank
		`)

	err := r.db.
		Preload("Clubs").
		Preload("Stats", func(db *gorm.DB) *gorm.DB {
			return db.
				Table("(?) AS player_stats", rankedStats).
				Select("player_stats.*")
		}).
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

	updates := map[string]interface{}{}
	if patch.ShowEmail != nil {
		updates["show_email"] = *patch.ShowEmail
	}
	if patch.ShowPhoneNumber != nil {
		updates["show_phone_number"] = *patch.ShowPhoneNumber
	}
	if len(updates) == 0 {
		return settings, nil
	}
	updates["updated_at"] = gorm.Expr("NOW()")

	err := r.db.Model(&domain.UserSettings{}).
		Where("user_id = ?", userID).
		Updates(updates).Error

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

func (r *UserRepository) CountByType(t domain.UserType) (int64, error) {
	var count int64

	err := r.db.Model(&domain.User{}).Where("type = ?", t).Count(&count).Error

	return count, err
}

func (r *UserRepository) InitStats(tx *gorm.DB, userID int64) error {
	return tx.FirstOrCreate(&domain.PlayerStats{}, domain.PlayerStats{
		UserID:           userID,
		RatingCategoryID: 1,
		Rating:           0,
	}).Error
}

func (r *UserRepository) InitSettings(tx *gorm.DB, userID int64) error {
	return tx.FirstOrCreate(&domain.UserSettings{}, domain.UserSettings{
		UserID: userID,
	}).Error
}

func (r *UserRepository) WithTx(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

func (r *UserRepository) Transaction(fn func(txRepo *UserRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &UserRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *UserRepository) CreateApplication(app *domain.ApplicationJuridical) error {
	return r.db.Create(app).Error
}

func (r *UserRepository) AddUserToClub(userID int64, clubID int64) error {
	// Та же связь, что у GORM many2many club_managers (см. domain.User.Clubs / domain.Club.Managers).
	return r.db.Exec(`
		INSERT INTO club_managers (user_id, club_id)
		SELECT ?, ?
		WHERE NOT EXISTS (
			SELECT 1 FROM club_managers WHERE user_id = ? AND club_id = ?
		)`, userID, clubID, userID, clubID,
	).Error
}

func (r *UserRepository) GetDB() *gorm.DB {
	return r.db
}

// SearchJuridicalUsers ищет пользователей со статусом юрлица по имени и/или фамилии.
func (r *UserRepository) SearchJuridicalUsers(query string, limit int) ([]domain.User, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, nil
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	like := "%" + strings.ToLower(q) + "%"

	var users []domain.User
	err := r.db.Model(&domain.User{}).
		Select("id", "first_name", "last_name", "photo_url").
		Where("type = ?", domain.UserTypeJuridical).
		Where(`(
			LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR
			LOWER(TRIM(last_name || ' ' || first_name)) LIKE ? OR
			LOWER(TRIM(first_name || ' ' || last_name)) LIKE ?
		)`, like, like, like, like).
		Order("last_name ASC, first_name ASC").
		Limit(limit).
		Find(&users).Error
	return users, err
}