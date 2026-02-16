package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Group Database model info
// @Description Group type information
type Group struct {
	ID          uint    `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string  `gorm:"not null; unique;" json:"name,omitempty"`
	Description string  `gorm:"not null; " json:"description,omitempty"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active"`
	Users       []User  `gorm:"many2many:user_groups; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"users,omitempty"`
	Scopes      []Scope `gorm:"many2many:group_scopes; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"scopes,omitempty"`
	AppID       *uint   `gorm:"foreignkey:AppID OnDelete:SET NULL" json:"app_id,omitempty" swaggertype:"number"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Group) ToGet() *GroupGet {
	return &GroupGet{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Active:      m.Active,
		AppID:       m.AppID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *Group) CopyTo(target *GroupGet) {
	target.ID = m.ID
	target.Name = m.Name
	target.Description = m.Description
	target.Active = m.Active
	target.AppID = m.AppID
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// GroupPost model info
// @Description GroupPost type information
type GroupPost struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty"`
	Description *string `gorm:"not null; " json:"description,omitempty"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active"`
}

// GroupGet model info
// @Description GroupGet type information
type GroupGet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string `gorm:"not null; unique;" json:"name,omitempty"`
	Description string `gorm:"not null; " json:"description,omitempty"`
	Active      *bool  `gorm:"default:true; constraint:not null;" json:"active"`

	AppID *uint `gorm:"foreignkey:AppID OnDelete:SET NULL" json:"app_id,omitempty" swaggertype:"number"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// GroupPut model info
// @Description GroupPut type information
type GroupPut struct {
	ID          *uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty" required:"false"`
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active" required:"false"`
}

// GroupPatch model info
// @Description GroupPatch type information
type GroupPatch struct {
	Name        *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
	Active      *bool   `gorm:"default:true; constraint:not null;" json:"active" required:"false"`
}

// Define Generic Item Pool for single User responses
var GroupPool = common.NewItemPool[Group]()
var GroupGetPool = common.NewItemPool[GroupGet]()

// Define Generic Item Pool for UserGet (API Response)
var GroupGetItemPool = common.NewItemPool[GroupGet]()
var GroupPostItemPool = common.NewItemPool[GroupPost]()
var GroupPatchItemPool = common.NewItemPool[GroupPatch]()

// Define Generic Slice Pool for List responses
var GroupsPool = common.NewSlicePool[GroupGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Group) Reset()      { *u = Group{} }
func (u *GroupGet) Reset()   { *u = GroupGet{} }
func (u *GroupPost) Reset()  { *u = GroupPost{} }
func (u *GroupPatch) Reset() { *u = GroupPatch{} }
