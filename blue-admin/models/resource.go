package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Resource Database model info
// @Description Resource type information
type Resource struct {
	ID          uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string `gorm:"not null; unique;" json:"name,omitempty"`
	RoutePath   string `gorm:"not null;" json:"route_path,omitempty"`
	Method      string `gorm:"not null;" json:"method,omitempty"`
	Description string `gorm:"not null; " json:"description,omitempty"`
	ScopeID     *uint  `gorm:"foreignkey:ScopeID OnDelete:SET NULL" json:"scope_id,omitempty" swaggertype:"number"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Resource) ToGet() *ResourceGet {
	return &ResourceGet{
		ID:          m.ID,
		Name:        m.Name,
		RoutePath:   m.RoutePath,
		Method:      m.Method,
		Description: m.Description,
		ScopeID:     m.ScopeID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *Resource) CopyTo(target *ResourceGet) {
	target.ID = m.ID
	target.Name = m.Name
	target.RoutePath = m.RoutePath
	target.Method = m.Method
	target.Description = m.Description
	target.ScopeID = m.ScopeID
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// ResourcePost model info
// @Description ResourcePost type information
type ResourcePost struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty"`
	RoutePath   *string `gorm:"not null;" json:"route_path,omitempty"`
	Method      *string `gorm:"not null;" json:"method,omitempty"`
	Description *string `gorm:"not null; " json:"description,omitempty"`
}

// ResourceGet model info
// @Description ResourceGet type information
type ResourceGet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string `gorm:"not null; unique;" json:"name,omitempty"`
	RoutePath   string `gorm:"not null;" json:"route_path,omitempty"`
	Method      string `gorm:"not null;" json:"method,omitempty"`
	Description string `gorm:"not null; " json:"description,omitempty"`
	ScopeID     *uint  `gorm:"foreignkey:ScopeID OnDelete:SET NULL" json:"scope_id,omitempty" swaggertype:"number"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// ResourcePut model info
// @Description ResourcePut type information
type ResourcePut struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	RoutePath   *string `gorm:"not null;" json:"route_path,omitempty" required:"false"`
	Method      *string `gorm:"not null;" json:"method,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
}

// ResourcePatch model info
// @Description ResourcePatch type information
type ResourcePatch struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	RoutePath   *string `gorm:"not null;" json:"route_path,omitempty" required:"false"`
	Method      *string `gorm:"not null;" json:"method,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
}

// Define Generic Item Pool for single User responses
var ResourcePool = common.NewItemPool[Resource]()
var ResourceGetPool = common.NewItemPool[ResourceGet]()

// Define Generic Item Pool for UserGet (API Response)
var ResourceGetItemPool = common.NewItemPool[ResourceGet]()
var ResourcePostItemPool = common.NewItemPool[ResourcePost]()
var ResourcePatchItemPool = common.NewItemPool[ResourcePatch]()

// Define Generic Slice Pool for List responses
var ResourcesPool = common.NewSlicePool[ResourceGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Resource) Reset()      { *u = Resource{} }
func (u *ResourceGet) Reset()   { *u = ResourceGet{} }
func (u *ResourcePost) Reset()  { *u = ResourcePost{} }
func (u *ResourcePatch) Reset() { *u = ResourcePatch{} }
