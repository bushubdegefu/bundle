package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// App Database model info
// @Description App type information
type App struct {
	ID          uint    `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string  `gorm:"not null; unique;" json:"name,omitempty"`
	UUID        string  `gorm:"not null; unique;" json:"uuid,omitempty"`
	RedirectURL string  `gorm:"type:string;" json:"redirect_url"`
	SwaggerURL  string  `gorm:"constraint:not null; unique; type:string;" json:"swagger_url"`
	RedirectON  *bool   `gorm:"constraint:not null;" json:"redirect_on"`
	Active      *bool   `gorm:"constraint:not null;" json:"active"`
	Description string  `gorm:"not null; " json:"description,omitempty"`
	Groups      []Group `gorm:"association_foreignkey:AppID constraint:OnUpdate:SET NULL OnDelete:SET NULL" json:"groups,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *App) ToGet() *AppGet {
	return &AppGet{
		ID:          m.ID,
		Name:        m.Name,
		UUID:        m.UUID,
		RedirectURL: m.RedirectURL,
		SwaggerURL:  m.SwaggerURL,
		RedirectON:  m.RedirectON,
		Active:      m.Active,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *App) CopyTo(target *AppGet) {
	target.ID = m.ID
	target.Name = m.Name
	target.UUID = m.UUID
	target.RedirectURL = m.RedirectURL
	target.SwaggerURL = m.SwaggerURL
	target.RedirectON = m.RedirectON
	target.Active = m.Active
	target.Description = m.Description
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// AppPost model info
// @Description AppPost type information
type AppPost struct {
	Name *string `gorm:"not null; unique;" json:"name,omitempty"`

	RedirectURL *string `gorm:"type:string;" json:"redirect_url"`
	SwaggerURL  *string `gorm:"constraint:not null; unique; type:string;" json:"swagger_url"`
	RedirectON  *bool   `gorm:"constraint:not null;" json:"redirect_on"`
	Active      *bool   `gorm:"constraint:not null;" json:"active"`
	Description *string `gorm:"not null; " json:"description,omitempty"`
}

// AppGet model info
// @Description AppGet type information
type AppGet struct {
	ID          uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Name        string `gorm:"not null; unique;" json:"name,omitempty"`
	UUID        string `gorm:"not null; unique;" json:"uuid,omitempty"`
	RedirectURL string `gorm:"type:string;" json:"redirect_url"`
	SwaggerURL  string `gorm:"constraint:not null; unique; type:string;" json:"swagger_url"`
	RedirectON  *bool  `gorm:"constraint:not null;" json:"redirect_on"`
	Active      *bool  `gorm:"constraint:not null;" json:"active"`
	Description string `gorm:"not null; " json:"description,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// AppPut model info
// @Description AppPut type information
type AppPut struct {
	ID   *uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty" required:"false"`
	Name *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`

	RedirectURL *string `gorm:"type:string;" json:"redirect_url" required:"false"`
	SwaggerURL  *string `gorm:"constraint:not null; unique; type:string;" json:"swagger_url" required:"false"`
	RedirectON  *bool   `gorm:"constraint:not null;" json:"redirect_on" required:"false"`
	Active      *bool   `gorm:"constraint:not null;" json:"active" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
}

// AppPatch model info
// @Description AppPatch type information
type AppPatch struct {
	Name *string `gorm:"not null; unique;" json:"name,omitempty" required:"false"`

	RedirectURL *string `gorm:"type:string;" json:"redirect_url" required:"false"`
	SwaggerURL  *string `gorm:"constraint:not null; unique; type:string;" json:"swagger_url" required:"false"`
	RedirectON  *bool   `gorm:"constraint:not null;" json:"redirect_on" required:"false"`
	Active      *bool   `gorm:"constraint:not null;" json:"active" required:"false"`
	Description *string `gorm:"not null; " json:"description,omitempty" required:"false"`
}

// Define Generic Item Pool for single User responses
var AppPool = common.NewItemPool[App]()
var AppGetPool = common.NewItemPool[AppGet]()

// Define Generic Item Pool for UserGet (API Response)
var AppGetItemPool = common.NewItemPool[AppGet]()
var AppPostItemPool = common.NewItemPool[AppPost]()
var AppPatchItemPool = common.NewItemPool[AppPatch]()

// Define Generic Slice Pool for List responses
var AppsPool = common.NewSlicePool[AppGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *App) Reset()      { *u = App{} }
func (u *AppGet) Reset()   { *u = AppGet{} }
func (u *AppPost) Reset()  { *u = AppPost{} }
func (u *AppPatch) Reset() { *u = AppPatch{} }
