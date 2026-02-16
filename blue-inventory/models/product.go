package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Product Database model info
// @Description Product type information
type Product struct {
	ID          uint64  `gorm:"primaryKey" json:"id"`
	SKU         string  `gorm:"not null;unique" json:"sku"`
	Name        string  `gorm:"not null" json:"name"`
	Description string  `json:"description"`
	SafetyStock *uint64 `json:"safety_stock"`
	Active      *bool   `gorm:"default:true" json:"active"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Product) ToGet() *ProductGet {
	return &ProductGet{
		ID:          m.ID,
		SKU:         m.SKU,
		Name:        m.Name,
		Description: m.Description,
		SafetyStock: m.SafetyStock,
		Active:      m.Active,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *Product) CopyTo(target *ProductGet) {
	target.ID = m.ID
	target.SKU = m.SKU
	target.Name = m.Name
	target.Description = m.Description
	target.SafetyStock = m.SafetyStock
	target.Active = m.Active
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// ProductPost model info
// @Description ProductPost type information
type ProductPost struct {
	SKU         *string `gorm:"not null;unique" json:"sku"`
	Name        *string `gorm:"not null" json:"name"`
	Description *string `json:"description"`
	SafetyStock *uint64 `json:"safety_stock"`
	Active      *bool   `gorm:"default:true" json:"active"`
}

// ProductGet model info
// @Description ProductGet type information
type ProductGet struct {
	ID          uint64  `gorm:"primaryKey" json:"id"`
	SKU         string  `gorm:"not null;unique" json:"sku"`
	Name        string  `gorm:"not null" json:"name"`
	Description string  `json:"description"`
	SafetyStock *uint64 `json:"safety_stock"`
	Active      *bool   `gorm:"default:true" json:"active"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// ProductPut model info
// @Description ProductPut type information
type ProductPut struct {
	SKU         *string `gorm:"not null;unique" json:"sku" required:"false"`
	Name        *string `gorm:"not null" json:"name" required:"false"`
	Description *string `json:"description" required:"false"`

	Active *bool `gorm:"default:true" json:"active" required:"false"`
}

// ProductPatch model info
// @Description ProductPatch type information
type ProductPatch struct {
	SKU         *string  `gorm:"not null;unique" json:"sku" required:"false"`
	Name        *string  `gorm:"not null" json:"name" required:"false"`
	Description *string  `json:"description" required:"false"`
	SafetyStock **uint64 `json:"safety_stock" required:"false"`
	Active      *bool    `gorm:"default:true" json:"active" required:"false"`
}

// Define Generic Item Pool for single User responses
var ProductPool = common.NewItemPool[Product]()
var ProductGetPool = common.NewItemPool[ProductGet]()

// Define Generic Item Pool for UserGet (API Response)
var ProductGetItemPool = common.NewItemPool[ProductGet]()
var ProductPostItemPool = common.NewItemPool[ProductPost]()
var ProductPatchItemPool = common.NewItemPool[ProductPatch]()

// Define Generic Slice Pool for List responses
var ProductsPool = common.NewSlicePool[ProductGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Product) Reset()      { *u = Product{} }
func (u *ProductGet) Reset()   { *u = ProductGet{} }
func (u *ProductPost) Reset()  { *u = ProductPost{} }
func (u *ProductPatch) Reset() { *u = ProductPatch{} }
