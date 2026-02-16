package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Warehouse Database model info
// @Description Warehouse type information
type Warehouse struct {
	ID       uint64 `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"not null;unique" json:"name"`
	Location string `gorm:"not null" json:"location"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Warehouse) ToGet() *WarehouseGet {
	return &WarehouseGet{
		ID:        m.ID,
		Name:      m.Name,
		Location:  m.Location,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (m *Warehouse) CopyTo(target *WarehouseGet) {
	target.ID = m.ID
	target.Name = m.Name
	target.Location = m.Location
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// WarehousePost model info
// @Description WarehousePost type information
type WarehousePost struct {
	Name     *string `gorm:"not null;unique" json:"name"`
	Location *string `gorm:"not null" json:"location"`
}

// WarehouseGet model info
// @Description WarehouseGet type information
type WarehouseGet struct {
	ID       uint64 `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"not null;unique" json:"name"`
	Location string `gorm:"not null" json:"location"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// WarehousePut model info
// @Description WarehousePut type information
type WarehousePut struct {
	Name     *string `gorm:"not null;unique" json:"name" required:"false"`
	Location *string `gorm:"not null" json:"location" required:"false"`
}

// WarehousePatch model info
// @Description WarehousePatch type information
type WarehousePatch struct {
	Name     *string `gorm:"not null;unique" json:"name" required:"false"`
	Location *string `gorm:"not null" json:"location" required:"false"`
}

// Define Generic Item Pool for single User responses
var WarehousePool = common.NewItemPool[Warehouse]()
var WarehouseGetPool = common.NewItemPool[WarehouseGet]()

// Define Generic Item Pool for UserGet (API Response)
var WarehouseGetItemPool = common.NewItemPool[WarehouseGet]()
var WarehousePostItemPool = common.NewItemPool[WarehousePost]()
var WarehousePatchItemPool = common.NewItemPool[WarehousePatch]()

// Define Generic Slice Pool for List responses
var WarehousesPool = common.NewSlicePool[WarehouseGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Warehouse) Reset()      { *u = Warehouse{} }
func (u *WarehouseGet) Reset()   { *u = WarehouseGet{} }
func (u *WarehousePost) Reset()  { *u = WarehousePost{} }
func (u *WarehousePatch) Reset() { *u = WarehousePatch{} }
