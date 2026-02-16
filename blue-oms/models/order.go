package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Order Database model info
// @Description Order type information
type Order struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	OrderNumber       string  `gorm:"not null;unique" json:"order_number"`
	CustomerID        *uint64 `gorm:"not null" json:"customer_id"`
	Status            string  `gorm:"not null" json:"status"`
	PaymentStatus     string  `gorm:"not null" json:"payment_status"`
	FulfillmentStatus string  `gorm:"not null" json:"fulfillment_status"`
	Currency          string  `gorm:"not null" json:"currency"`
	SubtotalAmount    float64 `gorm:"not null" json:"subtotal_amount"`
	TaxAmount         float64 `gorm:"not null" json:"tax_amount"`
	ShippingAmount    float64 `gorm:"not null" json:"shipping_amount"`
	DiscountAmount    float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount       float64 `gorm:"not null" json:"total_amount"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Order) ToGet() *OrderGet {
	return &OrderGet{
		ID:                m.ID,
		OrderNumber:       m.OrderNumber,
		CustomerID:        m.CustomerID,
		Status:            m.Status,
		PaymentStatus:     m.PaymentStatus,
		FulfillmentStatus: m.FulfillmentStatus,
		Currency:          m.Currency,
		SubtotalAmount:    m.SubtotalAmount,
		TaxAmount:         m.TaxAmount,
		ShippingAmount:    m.ShippingAmount,
		DiscountAmount:    m.DiscountAmount,
		TotalAmount:       m.TotalAmount,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func (m *Order) CopyTo(target *OrderGet) {
	target.ID = m.ID
	target.OrderNumber = m.OrderNumber
	target.CustomerID = m.CustomerID
	target.Status = m.Status
	target.PaymentStatus = m.PaymentStatus
	target.FulfillmentStatus = m.FulfillmentStatus
	target.Currency = m.Currency
	target.SubtotalAmount = m.SubtotalAmount
	target.TaxAmount = m.TaxAmount
	target.ShippingAmount = m.ShippingAmount
	target.DiscountAmount = m.DiscountAmount
	target.TotalAmount = m.TotalAmount
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// OrderPost model info
// @Description OrderPost type information
type OrderPost struct {
	OrderNumber       *string  `gorm:"not null;unique" json:"order_number"`
	CustomerID        *uint64  `gorm:"not null" json:"customer_id"`
	Status            *string  `gorm:"not null" json:"status"`
	PaymentStatus     *string  `gorm:"not null" json:"payment_status"`
	FulfillmentStatus *string  `gorm:"not null" json:"fulfillment_status"`
	Currency          *string  `gorm:"not null" json:"currency"`
	SubtotalAmount    *float64 `gorm:"not null" json:"subtotal_amount"`
	TaxAmount         *float64 `gorm:"not null" json:"tax_amount"`
	ShippingAmount    *float64 `gorm:"not null" json:"shipping_amount"`
	DiscountAmount    *float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount       *float64 `gorm:"not null" json:"total_amount"`
}

// OrderGet model info
// @Description OrderGet type information
type OrderGet struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	OrderNumber       string  `gorm:"not null;unique" json:"order_number"`
	CustomerID        *uint64 `gorm:"not null" json:"customer_id"`
	Status            string  `gorm:"not null" json:"status"`
	PaymentStatus     string  `gorm:"not null" json:"payment_status"`
	FulfillmentStatus string  `gorm:"not null" json:"fulfillment_status"`
	Currency          string  `gorm:"not null" json:"currency"`
	SubtotalAmount    float64 `gorm:"not null" json:"subtotal_amount"`
	TaxAmount         float64 `gorm:"not null" json:"tax_amount"`
	ShippingAmount    float64 `gorm:"not null" json:"shipping_amount"`
	DiscountAmount    float64 `gorm:"not null" json:"discount_amount"`
	TotalAmount       float64 `gorm:"not null" json:"total_amount"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// OrderPut model info
// @Description OrderPut type information
type OrderPut struct {
	Status            *string  `gorm:"not null" json:"status" required:"false"`
	PaymentStatus     *string  `gorm:"not null" json:"payment_status" required:"false"`
	FulfillmentStatus *string  `gorm:"not null" json:"fulfillment_status" required:"false"`
	Currency          *string  `gorm:"not null" json:"currency" required:"false"`
	SubtotalAmount    *float64 `gorm:"not null" json:"subtotal_amount" required:"false"`
	TaxAmount         *float64 `gorm:"not null" json:"tax_amount" required:"false"`
	ShippingAmount    *float64 `gorm:"not null" json:"shipping_amount" required:"false"`
	DiscountAmount    *float64 `gorm:"not null" json:"discount_amount" required:"false"`
	TotalAmount       *float64 `gorm:"not null" json:"total_amount" required:"false"`
}

// OrderPatch model info
// @Description OrderPatch type information
type OrderPatch struct {
	Status            *string  `gorm:"not null" json:"status" required:"false"`
	PaymentStatus     *string  `gorm:"not null" json:"payment_status" required:"false"`
	FulfillmentStatus *string  `gorm:"not null" json:"fulfillment_status" required:"false"`
	Currency          *string  `gorm:"not null" json:"currency" required:"false"`
	SubtotalAmount    *float64 `gorm:"not null" json:"subtotal_amount" required:"false"`
	TaxAmount         *float64 `gorm:"not null" json:"tax_amount" required:"false"`
	ShippingAmount    *float64 `gorm:"not null" json:"shipping_amount" required:"false"`
	DiscountAmount    *float64 `gorm:"not null" json:"discount_amount" required:"false"`
	TotalAmount       *float64 `gorm:"not null" json:"total_amount" required:"false"`
}

// Define Generic Item Pool for single User responses
var OrderPool = common.NewItemPool[Order]()
var OrderGetPool = common.NewItemPool[OrderGet]()

// Define Generic Item Pool for UserGet (API Response)
var OrderGetItemPool = common.NewItemPool[OrderGet]()
var OrderPostItemPool = common.NewItemPool[OrderPost]()
var OrderPatchItemPool = common.NewItemPool[OrderPatch]()

// Define Generic Slice Pool for List responses
var OrdersPool = common.NewSlicePool[OrderGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Order) Reset()      { *u = Order{} }
func (u *OrderGet) Reset()   { *u = OrderGet{} }
func (u *OrderPost) Reset()  { *u = OrderPost{} }
func (u *OrderPatch) Reset() { *u = OrderPatch{} }
