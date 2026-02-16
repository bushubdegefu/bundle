package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Refund Database model info
// @Description Refund type information
type Refund struct {
	ID        uint64  `gorm:"primaryKey" json:"id"`
	OrderID   *uint64 `gorm:"not null" json:"order_id"`
	PaymentID *uint64 `gorm:"not null" json:"payment_id"`
	Amount    float64 `gorm:"not null" json:"amount"`
	Reason    string  `gorm:"not null" json:"reason"`
	Status    string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Refund) ToGet() *RefundGet {
	return &RefundGet{
		ID:        m.ID,
		OrderID:   m.OrderID,
		PaymentID: m.PaymentID,
		Amount:    m.Amount,
		Reason:    m.Reason,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (m *Refund) CopyTo(target *RefundGet) {
	target.ID = m.ID
	target.OrderID = m.OrderID
	target.PaymentID = m.PaymentID
	target.Amount = m.Amount
	target.Reason = m.Reason
	target.Status = m.Status
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// RefundPost model info
// @Description RefundPost type information
type RefundPost struct {
	OrderID   *uint64  `gorm:"not null" json:"order_id"`
	PaymentID *uint64  `gorm:"not null" json:"payment_id"`
	Amount    *float64 `gorm:"not null" json:"amount"`
	Reason    *string  `gorm:"not null" json:"reason"`
	Status    *string  `gorm:"not null" json:"status"`
}

// RefundGet model info
// @Description RefundGet type information
type RefundGet struct {
	ID        uint64  `gorm:"primaryKey" json:"id"`
	OrderID   *uint64 `gorm:"not null" json:"order_id"`
	PaymentID *uint64 `gorm:"not null" json:"payment_id"`
	Amount    float64 `gorm:"not null" json:"amount"`
	Reason    string  `gorm:"not null" json:"reason"`
	Status    string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// RefundPut model info
// @Description RefundPut type information
type RefundPut struct {
	Amount *float64 `gorm:"not null" json:"amount" required:"false"`
	Reason *string  `gorm:"not null" json:"reason" required:"false"`
	Status *string  `gorm:"not null" json:"status" required:"false"`
}

// RefundPatch model info
// @Description RefundPatch type information
type RefundPatch struct {
	PaymentID **uint64 `gorm:"not null" json:"payment_id" required:"false"`
	Amount    *float64 `gorm:"not null" json:"amount" required:"false"`
	Reason    *string  `gorm:"not null" json:"reason" required:"false"`
	Status    *string  `gorm:"not null" json:"status" required:"false"`
}

// Define Generic Item Pool for single User responses
var RefundPool = common.NewItemPool[Refund]()
var RefundGetPool = common.NewItemPool[RefundGet]()

// Define Generic Item Pool for UserGet (API Response)
var RefundGetItemPool = common.NewItemPool[RefundGet]()
var RefundPostItemPool = common.NewItemPool[RefundPost]()
var RefundPatchItemPool = common.NewItemPool[RefundPatch]()

// Define Generic Slice Pool for List responses
var RefundsPool = common.NewSlicePool[RefundGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Refund) Reset()      { *u = Refund{} }
func (u *RefundGet) Reset()   { *u = RefundGet{} }
func (u *RefundPost) Reset()  { *u = RefundPost{} }
func (u *RefundPatch) Reset() { *u = RefundPatch{} }
