package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Scope Database model info
// @Description Scope type information
type Scope struct {
	ID          uint       `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string     `gorm:"not null; unique;" json:"name,omitempty"`
	Description string     `gorm:"not null; " json:"description,omitempty"`
	Active      *bool      `gorm:"default:true; constraint:not null;" json:"active"`
	Resources   []Resource `gorm:"association_foreignkey:ScopeID constraint:OnUpdate:SET NULL OnDelete:SET NULL" json:"resources,omitempty"`
	Groups      []Group    `gorm:"many2many:group_scopes; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"groups,omitempty"`
	Users       []User     `gorm:"many2many:user_scopes; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"users,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Scope) ToGet() *ScopeGet {
	return &ScopeGet{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Active:      m.Active,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *Scope) CopyTo(target *ScopeGet) {
	target.ID = m.ID
	target.Name = m.Name
	target.Description = m.Description
	target.Active = m.Active
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// ScopePost model info
// @Description ScopePost type information
type ScopePost struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty"`
	Description *string `gorm:"not null; " json:"description,omitempty"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active"`
}

// ScopeGet model info
// @Description ScopeGet type information
type ScopeGet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string `gorm:"not null; unique;" json:"name,omitempty"`
	Description string `gorm:"not null; " json:"description,omitempty"`
	Active      *bool  `gorm:"default:true; constraint:not null;" json:"active"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// ScopePut model info
// @Description ScopePut type information
type ScopePut struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active" required:"false"`
}

// ScopePatch model info
// @Description ScopePatch type information
type ScopePatch struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active" required:"false"`
}

// Define Generic Item Pool for single User responses
var ScopePool = common.NewItemPool[Scope]()
var ScopeGetPool = common.NewItemPool[ScopeGet]()

// Define Generic Item Pool for UserGet (API Response)
var ScopeGetItemPool = common.NewItemPool[ScopeGet]()
var ScopePostItemPool = common.NewItemPool[ScopePost]()
var ScopePatchItemPool = common.NewItemPool[ScopePatch]()

// Define Generic Slice Pool for List responses
var ScopesPool = common.NewSlicePool[ScopeGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Scope) Reset()      { *u = Scope{} }
func (u *ScopeGet) Reset()   { *u = ScopeGet{} }
func (u *ScopePost) Reset()  { *u = ScopePost{} }
func (u *ScopePatch) Reset() { *u = ScopePatch{} }
