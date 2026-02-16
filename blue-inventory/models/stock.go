package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Stock Database model info
// @Description Stock type information
type Stock struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	ProductID         *uint64 `gorm:"not null" json:"product_id"`
	WarehouseID       *uint64 `gorm:"not null" json:"warehouse_id"`
	AvailableQuantity int64   `gorm:"not null;default:0" json:"available_quantity"`
	ReservedQuantity  int64   `gorm:"not null;default:0" json:"reserved_quantity"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Stock) ToGet() *StockGet {
	return &StockGet{
		ID:                m.ID,
		ProductID:         m.ProductID,
		WarehouseID:       m.WarehouseID,
		AvailableQuantity: m.AvailableQuantity,
		ReservedQuantity:  m.ReservedQuantity,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func (m *Stock) CopyTo(target *StockGet) {
	target.ID = m.ID
	target.ProductID = m.ProductID
	target.WarehouseID = m.WarehouseID
	target.AvailableQuantity = m.AvailableQuantity
	target.ReservedQuantity = m.ReservedQuantity
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// StockPost model info
// @Description StockPost type information
type StockPost struct {
	ProductID         *uint64 `gorm:"not null" json:"product_id"`
	WarehouseID       *uint64 `gorm:"not null" json:"warehouse_id"`
	AvailableQuantity *int64  `gorm:"not null;default:0" json:"available_quantity"`
	ReservedQuantity  *int64  `gorm:"not null;default:0" json:"reserved_quantity"`
}

// StockGet model info
// @Description StockGet type information
type StockGet struct {
	ID                uint64  `gorm:"primaryKey" json:"id"`
	ProductID         *uint64 `gorm:"not null" json:"product_id"`
	WarehouseID       *uint64 `gorm:"not null" json:"warehouse_id"`
	AvailableQuantity int64   `gorm:"not null;default:0" json:"available_quantity"`
	ReservedQuantity  int64   `gorm:"not null;default:0" json:"reserved_quantity"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// StockPut model info
// @Description StockPut type information
type StockPut struct {
	AvailableQuantity *int64 `gorm:"not null;default:0" json:"available_quantity" required:"false"`
	ReservedQuantity  *int64 `gorm:"not null;default:0" json:"reserved_quantity" required:"false"`
}

// StockPatch model info
// @Description StockPatch type information
type StockPatch struct {
	AvailableQuantity *int64 `gorm:"not null;default:0" json:"available_quantity" required:"false"`
	ReservedQuantity  *int64 `gorm:"not null;default:0" json:"reserved_quantity" required:"false"`
}

// Define Generic Item Pool for single User responses
var StockPool = common.NewItemPool[Stock]()
var StockGetPool = common.NewItemPool[StockGet]()

// Define Generic Item Pool for UserGet (API Response)
var StockGetItemPool = common.NewItemPool[StockGet]()
var StockPostItemPool = common.NewItemPool[StockPost]()
var StockPatchItemPool = common.NewItemPool[StockPatch]()

// Define Generic Slice Pool for List responses
var StocksPool = common.NewSlicePool[StockGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Stock) Reset()      { *u = Stock{} }
func (u *StockGet) Reset()   { *u = StockGet{} }
func (u *StockPost) Reset()  { *u = StockPost{} }
func (u *StockPatch) Reset() { *u = StockPatch{} }
