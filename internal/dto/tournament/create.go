package tournament

import "time"

type CreateTournamentRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ClubID      int64      `json:"clubId"`
	StartDate   *time.Time `json:"startDate"`
	// Опционально: полный URL картинки (обычно после POST загрузки файла).
	CoverURL *string `json:"coverUrl,omitempty"`
	Bracket  *UpdateBracketRequest `json:"bracket"`
}
