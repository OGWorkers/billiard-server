package domain

import "time"

type ClubManagerInvitationStatus string

const (
	ClubManagerInvitationPending   ClubManagerInvitationStatus = "pending"
	ClubManagerInvitationApproved  ClubManagerInvitationStatus = "approved"
	ClubManagerInvitationRejected  ClubManagerInvitationStatus = "rejected"
	ClubManagerInvitationCancelled ClubManagerInvitationStatus = "cancelled"
)

// IsValidClubManagerInvitationRecipientResponse — ответ получателя на приглашение.
func IsValidClubManagerInvitationRecipientResponse(s ClubManagerInvitationStatus) bool {
	switch s {
	case ClubManagerInvitationApproved, ClubManagerInvitationRejected:
		return true
	default:
		return false
	}
}

// ClubManagerInvitation — заявка на назначение пользователя (юрлица) руководителем клуба.
type ClubManagerInvitation struct {
	ID int64 `gorm:"primaryKey"`

	ClubID      int64 `gorm:"not null;index"`
	SenderID    int64 `gorm:"not null;index"`
	RecipientID int64 `gorm:"not null;index"`

	Status ClubManagerInvitationStatus `gorm:"type:varchar(20);not null;default:'pending';index"`

	ExpiresAt time.Time `gorm:"not null;index"`

	CreatedAt time.Time
	UpdatedAt time.Time

	Club      Club `gorm:"foreignKey:ClubID"`
	Sender    User `gorm:"foreignKey:SenderID"`
	Recipient User `gorm:"foreignKey:RecipientID"`
}
