package repository

import (
	"time"

	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type TournamentApplicationRepository struct {
	db *gorm.DB
}

func NewTournamentApplicationRepository(db *gorm.DB) *TournamentApplicationRepository {
	return &TournamentApplicationRepository{db: db}
}

func (r *TournamentApplicationRepository) Create(app *domain.TournamentApplication) error {
	return r.db.Create(app).Error
}

func (r *TournamentApplicationRepository) GetByTournamentID(tournamentID int64) ([]domain.TournamentApplication, error) {
	var apps []domain.TournamentApplication
	err := r.db.Where("tournament_id = ?", tournamentID).Order("created_at DESC").Find(&apps).Error
	return apps, err
}

func (r *TournamentApplicationRepository) GetByUserID(userID int64) ([]domain.TournamentApplication, error) {
	var apps []domain.TournamentApplication
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&apps).Error
	return apps, err
}

func (r *TournamentApplicationRepository) GetByID(id int64) (*domain.TournamentApplication, error) {
	var app domain.TournamentApplication
	err := r.db.First(&app, id).Error
	return &app, err
}

func (r *TournamentApplicationRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.TournamentApplication{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TournamentApplicationRepository) CountByTournamentAndUser(tournamentID, userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&domain.TournamentApplication{}).
		Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
		Count(&count).Error
	return count, err
}

// CountRespondedApplicationsAfter — заявки пользователя со статусом approved/rejected,
// обновлённые позже seenAt (для бейджа «Мои заявки»). При seenAt == nil считаются все такие заявки.
func (r *TournamentApplicationRepository) CountRespondedApplicationsAfter(userID int64, seenAt *time.Time) (int64, error) {
	q := r.db.Model(&domain.TournamentApplication{}).
		Where("user_id = ?", userID).
		Where("status IN ?", []string{string(domain.ApplicationStatusApproved), string(domain.ApplicationStatusRejected)})
	if seenAt != nil {
		q = q.Where("updated_at > ?", *seenAt)
	}
	var count int64
	err := q.Count(&count).Error
	return count, err
}

// CountPendingApplicationsCreatedAfter — pending-заявки турнира, поданные после seenAt (бейдж организатора).
// При seenAt == nil учитываются все pending.
func (r *TournamentApplicationRepository) CountPendingApplicationsCreatedAfter(tournamentID int64, seenAt *time.Time) (int64, error) {
	q := r.db.Model(&domain.TournamentApplication{}).
		Where("tournament_id = ?", tournamentID).
		Where("status = ?", domain.ApplicationStatusPending)
	if seenAt != nil {
		q = q.Where("created_at > ?", *seenAt)
	}
	var count int64
	err := q.Count(&count).Error
	return count, err
}
