package repository

import (
	"errors"
	"time"

	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

var (
	ErrTournamentApplicationDuplicateActive = errors.New("duplicate active tournament application")
	ErrTournamentApplicationRejectedBlocked = errors.New("rejected tournament application exists")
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

// CreateOrResubmit — новая заявка; если есть отменённая (cancelled), строка удаляется и создаётся новая.
func (r *TournamentApplicationRepository) CreateOrResubmit(app *domain.TournamentApplication) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing domain.TournamentApplication
		err := tx.Where("tournament_id = ? AND user_id = ?", app.TournamentID, app.UserID).First(&existing).Error
		if err == nil {
			switch existing.Status {
			case domain.ApplicationStatusPending, domain.ApplicationStatusApproved:
				return ErrTournamentApplicationDuplicateActive
			case domain.ApplicationStatusRejected:
				return ErrTournamentApplicationRejectedBlocked
			case domain.ApplicationStatusCancelled:
				if err := tx.Delete(&existing).Error; err != nil {
					return err
				}
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return tx.Create(app).Error
	})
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

// TournamentApplicationWithTournament — заявка с полями турнира для списка «Мои заявки».
type TournamentApplicationWithTournament struct {
	domain.TournamentApplication
	TournamentTitle string `gorm:"column:tournament_title"`
	TournamentSlug  string `gorm:"column:tournament_slug"`
}

func (r *TournamentApplicationRepository) GetByUserIDWithTournament(userID int64) ([]TournamentApplicationWithTournament, error) {
	var rows []TournamentApplicationWithTournament
	err := r.db.
		Table("tournament_applications").
		Select("tournament_applications.*, tournaments.title AS tournament_title, tournaments.slug AS tournament_slug").
		Joins("JOIN tournaments ON tournaments.id = tournament_applications.tournament_id").
		Where("tournament_applications.user_id = ?", userID).
		Order("tournament_applications.created_at DESC").
		Scan(&rows).Error
	return rows, err
}

type OrganizerUnreadRow struct {
	TournamentID int64 `gorm:"column:tournament_id"`
	UnreadCount  int64 `gorm:"column:unread_count"`
}

// CountOrganizerUnreadByManager — pending-заявки по турнирам менеджера, не просмотренные организатором.
func (r *TournamentApplicationRepository) CountOrganizerUnreadByManager(userID int64) ([]OrganizerUnreadRow, error) {
	var rows []OrganizerUnreadRow
	err := r.db.Table("tournament_applications AS ta").
		Select("ta.tournament_id, COUNT(*) AS unread_count").
		Joins("INNER JOIN tournaments t ON t.id = ta.tournament_id").
		Joins("INNER JOIN club_managers cm ON cm.club_id = t.club_id AND cm.user_id = ?", userID).
		Joins("LEFT JOIN organizer_tournament_application_seen otas ON otas.user_id = ? AND otas.tournament_id = ta.tournament_id", userID).
		Where("ta.status = ?", domain.ApplicationStatusPending).
		Where("otas.seen_at IS NULL OR ta.created_at > otas.seen_at").
		Group("ta.tournament_id").
		Having("COUNT(*) > 0").
		Scan(&rows).Error
	return rows, err
}

func (r *TournamentApplicationRepository) GetByID(id int64) (*domain.TournamentApplication, error) {
	var app domain.TournamentApplication
	err := r.db.First(&app, id).Error
	return &app, err
}

func (r *TournamentApplicationRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.TournamentApplication{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *TournamentApplicationRepository) CountByTournamentAndUser(tournamentID, userID int64) (int64, error) {
	var count int64
	err := r.db.Model(&domain.TournamentApplication{}).
		Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
		Count(&count).Error
	return count, err
}

// CountMyApplicationsUnreadAfter — заявки пользователя на турниры для бейджа «Мои заявки»:
// pending (новые/ожидающие) и решения (approved/rejected/cancelled) после просмотра.
func (r *TournamentApplicationRepository) CountMyApplicationsUnreadAfter(userID int64, seenAt *time.Time) (int64, error) {
	activeStatuses := []string{
		string(domain.ApplicationStatusPending),
		string(domain.ApplicationStatusApproved),
		string(domain.ApplicationStatusRejected),
	}
	resolvedStatuses := []string{
		string(domain.ApplicationStatusApproved),
		string(domain.ApplicationStatusRejected),
		string(domain.ApplicationStatusCancelled),
	}

	var count int64
	var err error
	if seenAt == nil {
		err = r.db.Model(&domain.TournamentApplication{}).
			Where("user_id = ?", userID).
			Where("status IN ?", activeStatuses).
			Count(&count).Error
	} else {
		err = r.db.Model(&domain.TournamentApplication{}).
			Where("user_id = ?", userID).
			Where(
				"(status = ? AND created_at > ?) OR (status IN ? AND updated_at > ?)",
				domain.ApplicationStatusPending,
				*seenAt,
				resolvedStatuses,
				*seenAt,
			).
			Count(&count).Error
	}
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
