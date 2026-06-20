package domain

import "time"

type AppStatus string

const (
	AppStatusPendingReview   AppStatus = "pending_review"
	AppStatusAwaitingPayment AppStatus = "awaiting_payment"
	AppStatusPaymentPending  AppStatus = "payment_pending"
	AppStatusPaymentRejected AppStatus = "payment_rejected"
	AppStatusApproved        AppStatus = "approved"
	AppStatusRejected        AppStatus = "rejected"
	AppStatusCancelled       AppStatus = "cancelled"

	// AppStatusPending — устаревший алиас, оставлен для обратной совместимости в миграциях.
	AppStatusPending AppStatus = "pending"
)

// AppPlan — выбранный заявителем способ оформления подписки.
type AppPlan string

const (
	AppPlanPaid  AppPlan = "paid"
	AppPlanTrial AppPlan = "trial"
)

type ApplicationJuridical struct {
	ID int64 `gorm:"primaryKey"`
	UserID int64 `gorm:"not null"`
	User User `gorm:"foreignKey:UserID"`

	OrganizationName string `gorm:"size:100"`
	OrganizationType string `gorm:"type:varchar(3)"`
	OrganizationCode string `gorm:"size:20"`

	ClubID *int64 `gorm:"default:null"`
	Club   *Club  `gorm:"foreignKey:ClubID"`

	Status AppStatus `gorm:"type:varchar(20);default:'pending'"`

	Plan AppPlan `gorm:"type:varchar(10);default:'paid'"`

	PayerName string `gorm:"size:100"`

	AdminComment string `gorm:"size:100"`
	
	CreatedAt time.Time
	UpdatedAt time.Time
}