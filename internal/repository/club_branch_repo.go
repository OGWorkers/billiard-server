package repository

import (
	"billiard-server/internal/domain"

	"gorm.io/gorm"
)

type ClubBranchRepository struct {
	db *gorm.DB
}

func NewClubBranchRepository(db *gorm.DB) *ClubBranchRepository {
	return &ClubBranchRepository{db: db}
}

func (r *ClubBranchRepository) DB() *gorm.DB {
	return r.db
}

func (r *ClubBranchRepository) Create(b *domain.ClubBranch) (*domain.ClubBranch, error) {
	if err := r.db.Create(b).Error; err != nil {
		return nil, err
	}
	return b, nil
}

func (r *ClubBranchRepository) GetByID(id int64) (*domain.ClubBranch, error) {
	var b domain.ClubBranch
	err := r.db.Preload("Club").Preload("Club.Managers").First(&b, id).Error
	return &b, err
}

func (r *ClubBranchRepository) ListByClubID(clubID int64) ([]domain.ClubBranch, error) {
	var rows []domain.ClubBranch
	err := r.db.Where("club_id = ?", clubID).Order("is_primary DESC, id ASC").Find(&rows).Error
	return rows, err
}

func (r *ClubBranchRepository) CountByClubID(clubID int64) (int64, error) {
	var n int64
	err := r.db.Model(&domain.ClubBranch{}).Where("club_id = ?", clubID).Count(&n).Error
	return n, err
}

func (r *ClubBranchRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&domain.ClubBranch{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ClubBranchRepository) Delete(id int64) error {
	return r.db.Where("id = ?", id).Delete(&domain.ClubBranch{}).Error
}

func (r *ClubBranchRepository) ClearPrimaryForClub(clubID int64) error {
	return r.db.Model(&domain.ClubBranch{}).
		Where("club_id = ?", clubID).
		Update("is_primary", false).Error
}

func (r *ClubBranchRepository) SetPrimary(branchID int64, clubID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.ClubBranch{}).
			Where("club_id = ?", clubID).
			Update("is_primary", false).Error; err != nil {
			return err
		}
		return tx.Model(&domain.ClubBranch{}).
			Where("id = ? AND club_id = ?", branchID, clubID).
			Update("is_primary", true).Error
	})
}

func (r *ClubBranchRepository) GetPrimaryByClubID(clubID int64) (*domain.ClubBranch, error) {
	var b domain.ClubBranch
	err := r.db.Where("club_id = ? AND is_primary = ?", clubID, true).First(&b).Error
	return &b, err
}

func (r *ClubBranchRepository) FirstByClubIDOrderByID(clubID int64) (*domain.ClubBranch, error) {
	var b domain.ClubBranch
	err := r.db.Where("club_id = ?", clubID).Order("id ASC").First(&b).Error
	return &b, err
}

// ListWithCoordinatesForMap — филиалы с координатами и клубом (название для попапа).
func (r *ClubBranchRepository) CountTournamentsByBranchID(branchID int64) (int64, error) {
	var n int64
	err := r.db.Model(&domain.Tournament{}).Where("branch_id = ?", branchID).Count(&n).Error
	return n, err
}

func (r *ClubBranchRepository) ListWithCoordinatesForMap() ([]domain.ClubBranch, error) {
	var rows []domain.ClubBranch
	err := r.db.Model(&domain.ClubBranch{}).
		Preload("Club").
		Where("latitude IS NOT NULL AND longitude IS NOT NULL").
		Order("club_id ASC, id ASC").
		Find(&rows).Error
	return rows, err
}
