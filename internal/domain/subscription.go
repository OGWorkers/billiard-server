package domain

import "time"

type SubscriptionStatus string

const (
	SubscriptionTrialing  SubscriptionStatus = "trialing"
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionExpired   SubscriptionStatus = "expired"
	SubscriptionCancelled SubscriptionStatus = "cancelled"
)

// Subscription — платная подписка, дающая бизнес-возможности (клубы,
// объявления, турниры). Заводится после одобрения заявки администратором.
type Subscription struct {
	ID     int64 `gorm:"primaryKey"`
	UserID int64 `gorm:"uniqueIndex;not null"`
	User   User  `gorm:"foreignKey:UserID"`

	Status SubscriptionStatus `gorm:"type:varchar(20);default:'trialing'"`

	OrganizationName string `gorm:"size:100"`
	OrganizationType string `gorm:"size:10"`
	OrganizationCode string `gorm:"size:20"`

	StartedAt   time.Time
	TrialEndsAt *time.Time
	ExpiresAt   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsActive сообщает, действует ли подписка на момент now.
func (s *Subscription) IsActive(now time.Time) bool {
	if s == nil {
		return false
	}
	if s.Status == SubscriptionCancelled || s.Status == SubscriptionExpired {
		return false
	}
	if s.ExpiresAt != nil && now.After(*s.ExpiresAt) {
		return false
	}
	return true
}
