package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Payment Database model info
// @Description Payment type information
type Payment struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	OrderID           *uint64 `gorm:"not null" json:"order_id"`
	Provider          string  `gorm:"not null" json:"provider"`
	ProviderPaymentID string  `gorm:"not null;unique" json:"provider_payment_id"`
	Amount            float64 `gorm:"not null" json:"amount"`
	Status            string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Payment) ToGet() *PaymentGet {
	return &PaymentGet{
		ID:                m.ID,
		OrderID:           m.OrderID,
		Provider:          m.Provider,
		ProviderPaymentID: m.ProviderPaymentID,
		Amount:            m.Amount,
		Status:            m.Status,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func (m *Payment) CopyTo(target *PaymentGet) {
	target.ID = m.ID
	target.OrderID = m.OrderID
	target.Provider = m.Provider
	target.ProviderPaymentID = m.ProviderPaymentID
	target.Amount = m.Amount
	target.Status = m.Status
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// PaymentPost model info
// @Description PaymentPost type information
type PaymentPost struct {
	OrderID           *uint64  `gorm:"not null" json:"order_id"`
	Provider          *string  `gorm:"not null" json:"provider"`
	ProviderPaymentID *string  `gorm:"not null;unique" json:"provider_payment_id"`
	Amount            *float64 `gorm:"not null" json:"amount"`
	Status            *string  `gorm:"not null" json:"status"`
}

// PaymentGet model info
// @Description PaymentGet type information
type PaymentGet struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	OrderID           *uint64 `gorm:"not null" json:"order_id"`
	Provider          string  `gorm:"not null" json:"provider"`
	ProviderPaymentID string  `gorm:"not null;unique" json:"provider_payment_id"`
	Amount            float64 `gorm:"not null" json:"amount"`
	Status            string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// PaymentPut model info
// @Description PaymentPut type information
type PaymentPut struct {
	Provider *string `gorm:"not null" json:"provider" required:"false"`

	Amount *float64 `gorm:"not null" json:"amount" required:"false"`
	Status *string  `gorm:"not null" json:"status" required:"false"`
}

// PaymentPatch model info
// @Description PaymentPatch type information
type PaymentPatch struct {
	Provider *string `gorm:"not null" json:"provider" required:"false"`

	Amount *float64 `gorm:"not null" json:"amount" required:"false"`
	Status *string  `gorm:"not null" json:"status" required:"false"`
}

// Define Generic Item Pool for single User responses
var PaymentPool = common.NewItemPool[Payment]()
var PaymentGetPool = common.NewItemPool[PaymentGet]()

// Define Generic Item Pool for UserGet (API Response)
var PaymentGetItemPool = common.NewItemPool[PaymentGet]()
var PaymentPostItemPool = common.NewItemPool[PaymentPost]()
var PaymentPatchItemPool = common.NewItemPool[PaymentPatch]()

// Define Generic Slice Pool for List responses
var PaymentsPool = common.NewSlicePool[PaymentGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Payment) Reset()      { *u = Payment{} }
func (u *PaymentGet) Reset()   { *u = PaymentGet{} }
func (u *PaymentPost) Reset()  { *u = PaymentPost{} }
func (u *PaymentPatch) Reset() { *u = PaymentPatch{} }
