package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// OrderItem Database model info
// @Description OrderItem type information
type OrderItem struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	OrderID        *uint64 `gorm:"not null" json:"order_id"`
	ProductID      *uint64 `gorm:"not null" json:"product_id"`
	SKU            string  `gorm:"not null" json:"sku"`
	NameSnapshot   string  `gorm:"not null" json:"name_snapshot"`
	Quantity       int     `gorm:"not null" json:"quantity"`
	UnitPrice      float64 `gorm:"not null" json:"unit_price"`
	TaxAmount      float64 `gorm:"not null" json:"tax_amount"`
	DiscountAmount float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount    float64 `gorm:"not null" json:"total_amount"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *OrderItem) ToGet() *OrderItemGet {
	return &OrderItemGet{
		ID:             m.ID,
		OrderID:        m.OrderID,
		ProductID:      m.ProductID,
		SKU:            m.SKU,
		NameSnapshot:   m.NameSnapshot,
		Quantity:       m.Quantity,
		UnitPrice:      m.UnitPrice,
		TaxAmount:      m.TaxAmount,
		DiscountAmount: m.DiscountAmount,
		TotalAmount:    m.TotalAmount,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func (m *OrderItem) CopyTo(target *OrderItemGet) {
	target.ID = m.ID
	target.OrderID = m.OrderID
	target.ProductID = m.ProductID
	target.SKU = m.SKU
	target.NameSnapshot = m.NameSnapshot
	target.Quantity = m.Quantity
	target.UnitPrice = m.UnitPrice
	target.TaxAmount = m.TaxAmount
	target.DiscountAmount = m.DiscountAmount
	target.TotalAmount = m.TotalAmount
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// OrderItemPost model info
// @Description OrderItemPost type information
type OrderItemPost struct {
	OrderID        *uint64  `gorm:"not null" json:"order_id"`
	ProductID      *uint64  `gorm:"not null" json:"product_id"`
	SKU            *string  `gorm:"not null" json:"sku"`
	NameSnapshot   *string  `gorm:"not null" json:"name_snapshot"`
	Quantity       *int     `gorm:"not null" json:"quantity"`
	UnitPrice      *float64 `gorm:"not null" json:"unit_price"`
	TaxAmount      *float64 `gorm:"not null" json:"tax_amount"`
	DiscountAmount *float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount    *float64 `gorm:"not null" json:"total_amount"`
}

// OrderItemGet model info
// @Description OrderItemGet type information
type OrderItemGet struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	OrderID        *uint64 `gorm:"not null" json:"order_id"`
	ProductID      *uint64 `gorm:"not null" json:"product_id"`
	SKU            string  `gorm:"not null" json:"sku"`
	NameSnapshot   string  `gorm:"not null" json:"name_snapshot"`
	Quantity       int     `gorm:"not null" json:"quantity"`
	UnitPrice      float64 `gorm:"not null" json:"unit_price"`
	TaxAmount      float64 `gorm:"not null" json:"tax_amount"`
	DiscountAmount float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount    float64 `gorm:"not null" json:"total_amount"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// OrderItemPut model info
// @Description OrderItemPut type information
type OrderItemPut struct {
	SKU            *string  `gorm:"not null" json:"sku" required:"false"`
	NameSnapshot   *string  `gorm:"not null" json:"name_snapshot" required:"false"`
	Quantity       *int     `gorm:"not null" json:"quantity" required:"false"`
	UnitPrice      *float64 `gorm:"not null" json:"unit_price" required:"false"`
	TaxAmount      *float64 `gorm:"not null" json:"tax_amount" required:"false"`
	DiscountAmount *float64 `gorm:"not null" json:"discount_amount" required:"false"`
	TotalAmount    *float64 `gorm:"not null" json:"total_amount" required:"false"`
}

// OrderItemPatch model info
// @Description OrderItemPatch type information
type OrderItemPatch struct {
	OrderID        **uint64 `gorm:"not null" json:"order_id" required:"false"`
	ProductID      **uint64 `gorm:"not null" json:"product_id" required:"false"`
	SKU            *string  `gorm:"not null" json:"sku" required:"false"`
	NameSnapshot   *string  `gorm:"not null" json:"name_snapshot" required:"false"`
	Quantity       *int     `gorm:"not null" json:"quantity" required:"false"`
	UnitPrice      *float64 `gorm:"not null" json:"unit_price" required:"false"`
	TaxAmount      *float64 `gorm:"not null" json:"tax_amount" required:"false"`
	DiscountAmount *float64 `gorm:"not null" json:"discount_amount" required:"false"`
	TotalAmount    *float64 `gorm:"not null" json:"total_amount" required:"false"`
}

// Define Generic Item Pool for single User responses
var OrderItemPool = common.NewItemPool[OrderItem]()
var OrderItemGetPool = common.NewItemPool[OrderItemGet]()

// Define Generic Item Pool for UserGet (API Response)
var OrderItemGetItemPool = common.NewItemPool[OrderItemGet]()
var OrderItemPostItemPool = common.NewItemPool[OrderItemPost]()
var OrderItemPatchItemPool = common.NewItemPool[OrderItemPatch]()

// Define Generic Slice Pool for List responses
var OrderItemsPool = common.NewSlicePool[OrderItemGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *OrderItem) Reset()      { *u = OrderItem{} }
func (u *OrderItemGet) Reset()   { *u = OrderItemGet{} }
func (u *OrderItemPost) Reset()  { *u = OrderItemPost{} }
func (u *OrderItemPatch) Reset() { *u = OrderItemPatch{} }
