package club

import "time"

// UserSearchItem — подсказки поиска пользователей (физические и юридические лица).
type UserSearchItem struct {
	ID        int64   `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	PhotoURL  *string `json:"photoUrl,omitempty"`
}

// JuridicalUserSearchItem — устаревшее имя типа, JSON совпадает с UserSearchItem.
type JuridicalUserSearchItem = UserSearchItem

type CreateManagerInvitationBody struct {
	UserID int64 `json:"userId" binding:"required"`
}

type RespondManagerInvitationBody struct {
	Status string `json:"status" binding:"required"` // approved | rejected (accepted — устаревший синоним approved)
}

type ManagerInvitationResponse struct {
	ID          int64     `json:"id"`
	ClubID      int64     `json:"clubId"`
	ClubName    string    `json:"clubName"`
	SenderID    int64     `json:"senderId"`
	RecipientID int64     `json:"recipientId"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	ExpiresAt   time.Time `json:"expiresAt"`

	Sender    *ClubManagerDTO `json:"sender,omitempty"`
	Recipient *ClubManagerDTO `json:"recipient,omitempty"`
}
