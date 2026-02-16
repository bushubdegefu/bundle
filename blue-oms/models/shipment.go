package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Shipment Database model info
// @Description Shipment type information
type Shipment struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	OrderID        *uint64 `gorm:"not null" json:"order_id"`
	WarehouseID    *uint64 `gorm:"not null" json:"warehouse_id"`
	Carrier        string  `gorm:"not null" json:"carrier"`
	TrackingNumber string  `gorm:"not null;unique" json:"tracking_number"`
	Status         string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Shipment) ToGet() *ShipmentGet {
	return &ShipmentGet{
		ID:             m.ID,
		OrderID:        m.OrderID,
		WarehouseID:    m.WarehouseID,
		Carrier:        m.Carrier,
		TrackingNumber: m.TrackingNumber,
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func (m *Shipment) CopyTo(target *ShipmentGet) {
	target.ID = m.ID
	target.OrderID = m.OrderID
	target.WarehouseID = m.WarehouseID
	target.Carrier = m.Carrier
	target.TrackingNumber = m.TrackingNumber
	target.Status = m.Status
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// ShipmentPost model info
// @Description ShipmentPost type information
type ShipmentPost struct {
	OrderID        *uint64 `gorm:"not null" json:"order_id"`
	WarehouseID    *uint64 `gorm:"not null" json:"warehouse_id"`
	Carrier        *string `gorm:"not null" json:"carrier"`
	TrackingNumber *string `gorm:"not null;unique" json:"tracking_number"`
	Status         *string `gorm:"not null" json:"status"`
}

// ShipmentGet model info
// @Description ShipmentGet type information
type ShipmentGet struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	OrderID        *uint64 `gorm:"not null" json:"order_id"`
	WarehouseID    *uint64 `gorm:"not null" json:"warehouse_id"`
	Carrier        string  `gorm:"not null" json:"carrier"`
	TrackingNumber string  `gorm:"not null;unique" json:"tracking_number"`
	Status         string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// ShipmentPut model info
// @Description ShipmentPut type information
type ShipmentPut struct {
	Carrier *string `gorm:"not null" json:"carrier" required:"false"`

	Status *string `gorm:"not null" json:"status" required:"false"`
}

// ShipmentPatch model info
// @Description ShipmentPatch type information
type ShipmentPatch struct {
	Carrier *string `gorm:"not null" json:"carrier" required:"false"`

	Status *string `gorm:"not null" json:"status" required:"false"`
}

// Define Generic Item Pool for single User responses
var ShipmentPool = common.NewItemPool[Shipment]()
var ShipmentGetPool = common.NewItemPool[ShipmentGet]()

// Define Generic Item Pool for UserGet (API Response)
var ShipmentGetItemPool = common.NewItemPool[ShipmentGet]()
var ShipmentPostItemPool = common.NewItemPool[ShipmentPost]()
var ShipmentPatchItemPool = common.NewItemPool[ShipmentPatch]()

// Define Generic Slice Pool for List responses
var ShipmentsPool = common.NewSlicePool[ShipmentGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Shipment) Reset()      { *u = Shipment{} }
func (u *ShipmentGet) Reset()   { *u = ShipmentGet{} }
func (u *ShipmentPost) Reset()  { *u = ShipmentPost{} }
func (u *ShipmentPatch) Reset() { *u = ShipmentPatch{} }
