package ws

import (
	"strconv"
	"time"
)

// Каноничные имена событий — должны строго совпадать с фронтом.
const (
	EventTournamentUpdated             = "tournament.updated"
	EventTournamentParticipantsUpdated = "tournament.participants.updated"
	EventTournamentBracketUpdated      = "tournament.bracket.updated"
	EventTournamentMatchUpdated        = "tournament.match.updated"
)

// Event — то, что улетает клиенту в JSON.
type Event struct {
	Event     string    `json:"event"`
	Payload   any       `json:"payload,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// ClientCommand — то, что фронт шлёт серверу: subscribe / unsubscribe на комнаты.
type ClientCommand struct {
	Action string   `json:"action"`
	Rooms  []string `json:"rooms"`
}

const (
	ActionSubscribe   = "subscribe"
	ActionUnsubscribe = "unsubscribe"
)

// TournamentRoom — каноничное имя комнаты для турнира.
// Фронт должен формировать ровно так же.
func TournamentRoom(tournamentID int64) string {
	return "tournament:" + strconv.FormatInt(tournamentID, 10)
}
