package models

import (
	"time"

	"gorm.io/gorm"
)

type SubscriptionStatus string

const (
	StatusActive    SubscriptionStatus = "active"
	StatusCancelled SubscriptionStatus = "cancelled"
	StatusExpired   SubscriptionStatus = "expired"
)

type Subscription struct {
	ID          uint               `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      uint               `json:"user_id" gorm:"not null;index"`
	PlanID      uint               `json:"plan_id" gorm:"not null;index"`
	Status      SubscriptionStatus `json:"status" gorm:"not null;default:'active'"`
	StartDate   time.Time          `json:"start_date" gorm:"not null"`
	EndDate     *time.Time         `json:"end_date,omitempty"`
	CancelledAt *time.Time         `json:"cancelled_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   gorm.DeletedAt     `json:"deleted_at,omitempty" gorm:"index"`

	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Plan     Plan      `json:"plan,omitempty" gorm:"foreignKey:PlanID"`
	Billings []Billing `json:"billings,omitempty" gorm:"foreignKey:SubscriptionID"`
}

type BillingStatus string

const (
	BillingPaid    BillingStatus = "paid"
	BillingPending BillingStatus = "pending"
	BillingFailed  BillingStatus = "failed"
)

type Billing struct {
	ID             uint          `json:"id" gorm:"primaryKey;autoIncrement"`
	SubscriptionID uint          `json:"subscription_id" gorm:"not null;index"`
	Amount         float64       `json:"amount" gorm:"not null"`
	Status         BillingStatus `json:"status" gorm:"not null;default:'pending'"`
	BilledAt       time.Time     `json:"billed_at" gorm:"not null"`
	PaidAt         *time.Time    `json:"paid_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`

	Subscription Subscription `json:"subscription,omitempty" gorm:"foreignKey:SubscriptionID"`
}
