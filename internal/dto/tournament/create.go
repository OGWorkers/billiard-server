package tournament

import "time"

type CreateTournamentRequest struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	BilliardType string     `json:"billiardType"`
	Scale        string     `json:"scale"`
	ClubID       int64      `json:"clubId"`
	BranchID     int64      `json:"branchId" binding:"required"`
	StartDate    *time.Time `json:"startDate"`
	// Опционально: полный URL картинки (обычно после POST загрузки файла).
	CoverURL *string               `json:"coverUrl,omitempty"`
	Bracket  *UpdateBracketRequest `json:"bracket"`
}
