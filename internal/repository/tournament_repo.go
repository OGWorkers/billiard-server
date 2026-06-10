package repository

import (
	"billiard-server/internal/domain"
	"billiard-server/internal/dto/tournament"
	"billiard-server/internal/repository/scopes"
	"strings"
	"time"

	"gorm.io/gorm"
)

var tournamentSortColumns = map[string]string{
	"createdAt": "tournaments.created_at",
	"startDate": "tournaments.start_date",
}

func buildTournamentOrder(q tournament.ListQuery) string {
	column := "tournaments.created_at"
	if q.Sort != nil {
		if c, ok := tournamentSortColumns[*q.Sort]; ok {
			column = c
		}
	}

	direction := "DESC"
	if q.Order != nil && strings.EqualFold(*q.Order, "asc") {
		direction = "ASC"
	}

	return column + " " + direction + ", tournaments.id DESC"
}

func applyTournamentFilters(db *gorm.DB, q tournament.ListQuery) *gorm.DB {
	if q.ClubID != nil {
		db = db.Where("tournaments.club_id = ?", *q.ClubID)
	}

	if q.ParticipantID != nil {
		db = db.Scopes(scopes.ByParticipant(*q.ParticipantID))
	}

	if q.ManagerID != nil {
		db = db.Joins("JOIN club_managers cm ON cm.club_id = tournaments.club_id AND cm.user_id = ?", *q.ManagerID)
	}

	if q.Status != nil {
		db = db.Where("tournaments.status = ?", *q.Status)
	}

	if q.Search != nil {
		like := "%" + *q.Search + "%"
		db = db.Where("tournaments.title ILIKE ? OR tournaments.description ILIKE ?", like, like)
	}

	if q.DateFrom != nil {
		db = db.Where("tournaments.start_date >= ?", *q.DateFrom)
	}

	if q.DateTo != nil {
		db = db.Where("tournaments.start_date < ?", q.DateTo.AddDate(0, 0, 1))
	}

	return db
}

type TournamentRepository struct {
	db *gorm.DB
}

func NewTournamentRepository(db *gorm.DB) *TournamentRepository {
	return &TournamentRepository{db: db}
}

func (r *TournamentRepository) Create(t *domain.Tournament) (*domain.Tournament, error) {
	if err := r.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TournamentRepository) GetAll(q tournament.ListQuery) ([]domain.Tournament, int64, error) {
	base := applyTournamentFilters(r.db.Model(&domain.Tournament{}), q)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.Limit

	var tournaments []domain.Tournament

	err := applyTournamentFilters(r.db, q).
		Preload("Club").
		Preload("Branch").
		Order(buildTournamentOrder(q)).
		Offset(offset).
		Limit(q.Limit).
		Find(&tournaments).Error

	if err != nil {
		return nil, 0, err
	}

	if len(tournaments) > 0 {
		ids := make([]int64, len(tournaments))
		for i := range tournaments {
			ids[i] = tournaments[i].ID
		}
		counts, err := r.CountParticipantsByTournamentIDs(ids)
		if err != nil {
			return nil, 0, err
		}
		for i := range tournaments {
			tournaments[i].ParticipantsCount = counts[tournaments[i].ID]
		}
	}

	return tournaments, total, nil
}

func (r *TournamentRepository) CountParticipantsByTournamentIDs(ids []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	type countRow struct {
		TournamentID int64
		Count        int64
	}

	var rows []countRow
	err := r.db.Model(&domain.TournamentParticipant{}).
		Select("tournament_id, COUNT(*) AS count").
		Where("tournament_id IN ?", ids).
		Group("tournament_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.TournamentID] = int(row.Count)
	}

	return result, nil
}

func participantsBySeed(db *gorm.DB) *gorm.DB {
	return db.Order("seed ASC")
}

func (r *TournamentRepository) GetByID(id int64) (*domain.Tournament, error) {
	var t domain.Tournament
	err := r.db.
		Preload("Club").Preload("Club.Managers").
		Preload("Branch").
		Preload("Participants", participantsBySeed).Preload("Participants.User").
		Preload("Bracket").First(&t, id).
		Error
	return &t, err
}

func (r *TournamentRepository) GetBySlug(slug string) (*domain.Tournament, error) {
	var t domain.Tournament
	err := r.db.
		Preload("Club").Preload("Club.Managers").
		Preload("Branch").
		Preload("Participants", participantsBySeed).Preload("Participants.User").
		Preload("Bracket").
		Where("slug = ?", slug).First(&t).
		Error
	return &t, err
}

func (r *TournamentRepository) IsSlugTaken(slug string) (bool, error) {
	var n int64
	err := r.db.Model(&domain.Tournament{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *TournamentRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Updates(updates).Error
}

func (r *TournamentRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.Tournament{}).Error
}

func (r *TournamentRepository) AddPlayer(tournamentID, userID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		var maxSeed int
		err := tx.Model(&domain.TournamentParticipant{}).
			Where("tournament_id = ?", tournamentID).
			Select("COALESCE(MAX(seed), 0)").
			Scan(&maxSeed).Error
		if err != nil {
			return err
		}

		participant := domain.TournamentParticipant{
			TournamentID: tournamentID,
			UserID:       userID,
			Seed:         maxSeed + 1,
			Status:       domain.PlayerRegistered,
			RegisteredAt: time.Now(),
		}

		return tx.Create(&participant).Error
	})
}

func (r *TournamentRepository) RemovePlayer(tournamentID, userID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		if err := tx.
			Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
			Delete(&domain.TournamentParticipant{}).Error; err != nil {
			return err
		}

		var participants []domain.TournamentParticipant

		if err := tx.
			Where("tournament_id = ?", tournamentID).
			Order("seed ASC").
			Find(&participants).Error; err != nil {
			return err
		}

		for i := range participants {
			newSeed := i + 1
			if participants[i].Seed != newSeed {
				if err := tx.Model(&domain.TournamentParticipant{}).
					Where("id = ?", participants[i].ID).
					Update("seed", newSeed).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

func (r *TournamentRepository) UpdateSeeds(tournamentID int64, orderedUserIDs []int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for i, uid := range orderedUserIDs {
			if err := tx.Model(&domain.TournamentParticipant{}).
				Where("tournament_id = ? AND user_id = ?", tournamentID, uid).
				Update("seed", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *TournamentRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&domain.Tournament{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TournamentRepository) UpdateStatusTx(tx *gorm.DB, id int64, status string) error {
	return tx.Model(&domain.Tournament{}).Where("id = ?", id).Update("status", status).Error
}

func (r *TournamentRepository) CountParticipant(tournamentID, userID int64, count *int64) error {
	return r.db.Model(&domain.TournamentParticipant{}).
		Where("tournament_id = ? AND user_id = ?", tournamentID, userID).
		Count(count).Error
}

func (r *TournamentRepository) GetMatchesByBracketId(bracketID int64) ([]domain.Match, error) {
	var matches []domain.Match

	err := r.db.Where("bracket_id = ?", bracketID).Order("round ASC, match_order ASC").Find(&matches).Error

	if err != nil {
		return nil, err
	}

	return matches, nil
}

func (r *TournamentRepository) GetMatchesByBracketIdTx(tx *gorm.DB, bracketID int64) ([]domain.Match, error) {
	var matches []domain.Match
	err := tx.Where("bracket_id = ?", bracketID).Order("round ASC, match_order ASC").Find(&matches).Error
	if err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *TournamentRepository) GetParticipants(tournamentID int64) ([]domain.TournamentParticipant, error) {
	var participants []domain.TournamentParticipant

	err := r.db.
		Where("tournament_id = ?", tournamentID).
		Preload("User").
		Order("seed ASC").
		Find(&participants).Error

	if err != nil {
		return nil, err
	}

	return participants, nil
}

func (r *TournamentRepository) GetBracketByTournamentID(tournamentID int64) (*domain.Bracket, error) {
	var bracket domain.Bracket

	err := r.db.Where("tournament_id = ?", tournamentID).First(&bracket).Error

	if err != nil {
		return nil, err
	}

	return &bracket, nil
}

func (r *TournamentRepository) LockBracket(bracketID int64) error {
	return r.db.Model(&domain.Bracket{}).Where("id = ?", bracketID).Update("is_locked", true).Error
}

func (r *TournamentRepository) Count() (int64, error) {
	var count int64

	err := r.db.Model(&domain.Tournament{}).Count(&count).Error

	return count, err
}

func (r *TournamentRepository) CountByStatus(s domain.TournamentStatus) (int64, error) {
	var count int64

	err := r.db.Model(&domain.Tournament{}).Where("status = ?", s).Count(&count).Error

	return count, err
}

func (r *TournamentRepository) CountByBranchID(branchID int64) (int64, error) {
	var n int64
	err := r.db.Model(&domain.Tournament{}).Where("branch_id = ?", branchID).Count(&n).Error
	return n, err
}

func (r *TournamentRepository) GetByBracketID(bracketID int64) (*domain.Tournament, error) {
	var bracket domain.Bracket

	if err := r.db.First(&bracket, bracketID).Error; err != nil {
		return nil, err
	}

	var t domain.Tournament
	if err := r.db.
		Preload("Club").
		Preload("Branch").
		Preload("Club.Managers").
		First(&t, bracket.TournamentID).Error; err != nil {
		return nil, err
	}

	return &t, nil
}

// ListManagedTournamentIDs — id турниров клубов, где user является менеджером.
func (r *TournamentRepository) ListManagedTournamentIDs(userID int64) ([]int64, error) {
	var ids []int64
	err := r.db.Table("tournaments").
		Select("tournaments.id").
		Joins("JOIN club_managers cm ON cm.club_id = tournaments.club_id AND cm.user_id = ?", userID).
		Order("tournaments.id ASC").
		Pluck("tournaments.id", &ids).Error
	return ids, err
}
