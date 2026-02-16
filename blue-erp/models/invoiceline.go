package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// InvoiceLine Database model info
// @Description InvoiceLine type information
type InvoiceLine struct {
	ID          uint64  `gorm:"primaryKey" json:"id"`
	InvoiceID   *uint64 `gorm:"not null" json:"invoice_id"`
	Description string  `gorm:"not null" json:"description"`
	Quantity    int     `gorm:"not null" json:"quantity"`
	UnitPrice   float64 `gorm:"not null" json:"unit_price"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *InvoiceLine) ToGet() *InvoiceLineGet {
	return &InvoiceLineGet{
		ID:          m.ID,
		InvoiceID:   m.InvoiceID,
		Description: m.Description,
		Quantity:    m.Quantity,
		UnitPrice:   m.UnitPrice,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *InvoiceLine) CopyTo(target *InvoiceLineGet) {
	target.ID = m.ID
	target.InvoiceID = m.InvoiceID
	target.Description = m.Description
	target.Quantity = m.Quantity
	target.UnitPrice = m.UnitPrice
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// InvoiceLinePost model info
// @Description InvoiceLinePost type information
type InvoiceLinePost struct {
	InvoiceID   *uint64  `gorm:"not null" json:"invoice_id"`
	Description *string  `gorm:"not null" json:"description"`
	Quantity    *int     `gorm:"not null" json:"quantity"`
	UnitPrice   *float64 `gorm:"not null" json:"unit_price"`
}

// InvoiceLineGet model info
// @Description InvoiceLineGet type information
type InvoiceLineGet struct {
	ID          uint64  `gorm:"primaryKey" json:"id"`
	InvoiceID   *uint64 `gorm:"not null" json:"invoice_id"`
	Description string  `gorm:"not null" json:"description"`
	Quantity    int     `gorm:"not null" json:"quantity"`
	UnitPrice   float64 `gorm:"not null" json:"unit_price"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// InvoiceLinePut model info
// @Description InvoiceLinePut type information
type InvoiceLinePut struct {
	InvoiceID   **uint64 `gorm:"not null" json:"invoice_id" required:"false"`
	Description *string  `gorm:"not null" json:"description" required:"false"`
	Quantity    *int     `gorm:"not null" json:"quantity" required:"false"`
	UnitPrice   *float64 `gorm:"not null" json:"unit_price" required:"false"`
}

// InvoiceLinePatch model info
// @Description InvoiceLinePatch type information
type InvoiceLinePatch struct {
	InvoiceID   **uint64 `gorm:"not null" json:"invoice_id" required:"false"`
	Description *string  `gorm:"not null" json:"description" required:"false"`
	Quantity    *int     `gorm:"not null" json:"quantity" required:"false"`
	UnitPrice   *float64 `gorm:"not null" json:"unit_price" required:"false"`
}

// Define Generic Item Pool for single User responses
var InvoiceLinePool = common.NewItemPool[InvoiceLine]()
var InvoiceLineGetPool = common.NewItemPool[InvoiceLineGet]()

// Define Generic Item Pool for UserGet (API Response)
var InvoiceLineGetItemPool = common.NewItemPool[InvoiceLineGet]()
var InvoiceLinePostItemPool = common.NewItemPool[InvoiceLinePost]()
var InvoiceLinePatchItemPool = common.NewItemPool[InvoiceLinePatch]()

// Define Generic Slice Pool for List responses
var InvoiceLinesPool = common.NewSlicePool[InvoiceLineGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *InvoiceLine) Reset()      { *u = InvoiceLine{} }
func (u *InvoiceLineGet) Reset()   { *u = InvoiceLineGet{} }
func (u *InvoiceLinePost) Reset()  { *u = InvoiceLinePost{} }
func (u *InvoiceLinePatch) Reset() { *u = InvoiceLinePatch{} }
