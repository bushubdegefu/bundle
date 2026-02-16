package models

import (
	"time"

	"github.com/bushubdegefu/blue-bundle/common"
)

// StockMovement Database model info
// @Description StockMovement type information
type StockMovement struct {
	ID            uint64  `gorm:"primaryKey" json:"id"`
	StockID       *uint64 `gorm:"not null" json:"stock_id"`
	ReferenceID   *uint64 `json:"reference_id"`
	MovementType  string  `gorm:"not null" json:"movement_type"`
	Quantity      int64   `gorm:"not null" json:"quantity"`
	ReferenceType string  `json:"reference_type"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *StockMovement) ToGet() *StockMovementGet {
	return &StockMovementGet{
		ID:            m.ID,
		StockID:       m.StockID,
		ReferenceID:   m.ReferenceID,
		MovementType:  m.MovementType,
		Quantity:      m.Quantity,
		ReferenceType: m.ReferenceType,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

func (m *StockMovement) CopyTo(target *StockMovementGet) {
	target.ID = m.ID
	target.StockID = m.StockID
	target.ReferenceID = m.ReferenceID
	target.MovementType = m.MovementType
	target.Quantity = m.Quantity
	target.ReferenceType = m.ReferenceType
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// StockMovementPost model info
// @Description StockMovementPost type information
type StockMovementPost struct {
	StockID       *uint64 `gorm:"not null" json:"stock_id"`
	ReferenceID   *uint64 `json:"reference_id"`
	MovementType  *string `gorm:"not null" json:"movement_type"`
	Quantity      *int64  `gorm:"not null" json:"quantity"`
	ReferenceType *string `json:"reference_type"`
}

// StockMovementGet model info
// @Description StockMovementGet type information
type StockMovementGet struct {
	ID            uint64  `gorm:"primaryKey" json:"id"`
	StockID       *uint64 `gorm:"not null" json:"stock_id"`
	ReferenceID   *uint64 `json:"reference_id"`
	MovementType  string  `gorm:"not null" json:"movement_type"`
	Quantity      int64   `gorm:"not null" json:"quantity"`
	ReferenceType string  `json:"reference_type"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// StockMovementPut model info
// @Description StockMovementPut type information
type StockMovementPut struct {
	MovementType  *string `gorm:"not null" json:"movement_type" required:"false"`
	Quantity      *int64  `gorm:"not null" json:"quantity" required:"false"`
	ReferenceType *string `json:"reference_type" required:"false"`
}

// StockMovementPatch model info
// @Description StockMovementPatch type information
type StockMovementPatch struct {
	MovementType  *string `gorm:"not null" json:"movement_type" required:"false"`
	Quantity      *int64  `gorm:"not null" json:"quantity" required:"false"`
	ReferenceType *string `json:"reference_type" required:"false"`
}

// Define Generic Item Pool for single User responses
var StockMovementPool = common.NewItemPool[StockMovement]()
var StockMovementGetPool = common.NewItemPool[StockMovementGet]()

// Define Generic Item Pool for UserGet (API Response)
var StockMovementGetItemPool = common.NewItemPool[StockMovementGet]()
var StockMovementPostItemPool = common.NewItemPool[StockMovementPost]()
var StockMovementPatchItemPool = common.NewItemPool[StockMovementPatch]()

// Define Generic Slice Pool for List responses
var StockMovementsPool = common.NewSlicePool[StockMovementGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *StockMovement) Reset()      { *u = StockMovement{} }
func (u *StockMovementGet) Reset()   { *u = StockMovementGet{} }
func (u *StockMovementPost) Reset()  { *u = StockMovementPost{} }
func (u *StockMovementPatch) Reset() { *u = StockMovementPatch{} }
