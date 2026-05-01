package domain

import "time"

type Match struct {
	ID int64 `gorm:"primaryKey"`

	BracketID int64 `gorm:"index;not null"`

	Round      int `gorm:"index"`
	MatchOrder int `gorm:"index"`

	Player1ID *int64
	Player2ID *int64
	WinnerID  *int64

	Player1Score *int `gorm:"default:0"`
	Player2Score *int `gorm:"default:0"`

	Type             MatchType
	NextMatchID      *int64
	NextLoserMatchID *int64

	Status MatchStatus `gorm:"type:varchar(20);index;default:upcoming"`

	StartDate *time.Time
	EndDate   *time.Time
}

type MatchStatus string

const (
	MatchStatusUpcoming MatchStatus = "upcoming"
	MatchStatusOngoing  MatchStatus = "ongoing"
	MatchStatusPaused   MatchStatus = "paused"
	MatchStatusFinished MatchStatus = "finished"
)

type MatchType string

const (
	MatchTypeNormal     MatchType = "normal"
	MatchTypeThirdPlace MatchType = "third_place"
	MatchTypeWinners MatchType = "winners"
	MatchTypeLosers  MatchType = "losers"
	MatchTypeFinal   MatchType = "final"
)

func (m *Match) DetermineWinnerByScore() {
	if m.Player1Score == nil || m.Player2Score == nil {
		return
	}

	if *m.Player1Score > *m.Player2Score {
		m.WinnerID = m.Player1ID
	} else if *m.Player2Score > *m.Player1Score {
		m.WinnerID = m.Player2ID
	}
}

func (m *Match) FinishMatch(player1Score, player2Score int) {
	m.Player1Score = &player1Score
	m.Player2Score = &player2Score
	m.DetermineWinnerByScore()
	m.Status = MatchStatusFinished
	now := time.Now()
	m.EndDate = &now
}

func (m *Match) StartMatch() {
	m.Status = MatchStatusOngoing
	now := time.Now()
	m.StartDate = &now
}
