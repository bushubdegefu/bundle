package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Invoice Database model info
// @Description Invoice type information
type Invoice struct {
	ID            uint64  `gorm:"primaryKey" json:"id"`
	InvoiceNumber string  `gorm:"not null;unique" json:"invoice_number"`
	CustomerID    *uint64 `gorm:"not null" json:"customer_id"`
	TotalAmount   float64 `gorm:"not null" json:"total_amount"`
	Status        string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Invoice) ToGet() *InvoiceGet {
	return &InvoiceGet{
		ID:            m.ID,
		InvoiceNumber: m.InvoiceNumber,
		CustomerID:    m.CustomerID,
		TotalAmount:   m.TotalAmount,
		Status:        m.Status,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

func (m *Invoice) CopyTo(target *InvoiceGet) {
	target.ID = m.ID
	target.InvoiceNumber = m.InvoiceNumber
	target.CustomerID = m.CustomerID
	target.TotalAmount = m.TotalAmount
	target.Status = m.Status
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// InvoicePost model info
// @Description InvoicePost type information
type InvoicePost struct {
	InvoiceNumber *string  `gorm:"not null;unique" json:"invoice_number"`
	CustomerID    *uint64  `gorm:"not null" json:"customer_id"`
	TotalAmount   *float64 `gorm:"not null" json:"total_amount"`
	Status        *string  `gorm:"not null" json:"status"`
}

// InvoiceGet model info
// @Description InvoiceGet type information
type InvoiceGet struct {
	ID            uint64  `gorm:"primaryKey" json:"id"`
	InvoiceNumber string  `gorm:"not null;unique" json:"invoice_number"`
	CustomerID    *uint64 `gorm:"not null" json:"customer_id"`
	TotalAmount   float64 `gorm:"not null" json:"total_amount"`
	Status        string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// InvoicePut model info
// @Description InvoicePut type information
type InvoicePut struct {
	Status *string `gorm:"not null" json:"status" required:"false"`
}

// InvoicePatch model info
// @Description InvoicePatch type information
type InvoicePatch struct {
	TotalAmount *float64 `gorm:"not null" json:"total_amount" required:"false"`
	Status      *string  `gorm:"not null" json:"status" required:"false"`
}

// Define Generic Item Pool for single User responses
var InvoicePool = common.NewItemPool[Invoice]()
var InvoiceGetPool = common.NewItemPool[InvoiceGet]()

// Define Generic Item Pool for UserGet (API Response)
var InvoiceGetItemPool = common.NewItemPool[InvoiceGet]()
var InvoicePostItemPool = common.NewItemPool[InvoicePost]()
var InvoicePatchItemPool = common.NewItemPool[InvoicePatch]()

// Define Generic Slice Pool for List responses
var InvoicesPool = common.NewSlicePool[InvoiceGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Invoice) Reset()      { *u = Invoice{} }
func (u *InvoiceGet) Reset()   { *u = InvoiceGet{} }
func (u *InvoicePost) Reset()  { *u = InvoicePost{} }
func (u *InvoicePatch) Reset() { *u = InvoicePatch{} }
