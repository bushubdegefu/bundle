package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// User Database model info
// @Description User type information
type User struct {
	ID             uint       `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Email          string     `gorm:"not null; unique; type:string;" json:"email,omitempty"`
	FirstName      string     `gorm:"constraint:not null; type:string;" json:"first_name"`
	MiddleName     string     `gorm:"constraint:not null; type:string;" json:"middle_name"`
	LastName       string     `gorm:"constraint:not null; type:string;" json:"last_name"`
	Username       string     `gorm:"not null; unique;" json:"username,omitempty"`
	Password       string     `gorm:"not null;" json:"password,omitempty"`
	DateRegistered *time.Time `gorm:"constraint:not null; default:current_timestamp;" json:"date_registered,omitempty"`
	LastLogin      *time.Time `gorm:"constraint:not null;" json:"last_login,omitempty"`
	Disabled       *bool      `gorm:"default:true; constraint:not null;" json:"disabled"`
	UUID           string     `gorm:"constraint:not null; unique; type:string;" json:"uuid"`
	Groups         []Group    `gorm:"many2many:user_groups; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"groups,omitempty"`
	Scopes         []Scope    `gorm:"many2many:user_scopes; constraint:OnUpdate:CASCADE; OnDelete:CASCADE;" json:"scopes,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *User) ToGet() *UserGet {
	return &UserGet{
		ID:             m.ID,
		Email:          m.Email,
		FirstName:      m.FirstName,
		MiddleName:     m.MiddleName,
		LastName:       m.LastName,
		Username:       m.Username,
		Password:       m.Password,
		DateRegistered: m.DateRegistered,
		LastLogin:      m.LastLogin,
		Disabled:       m.Disabled,
		UUID:           m.UUID,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func (m *User) CopyTo(target *UserGet) {
	target.ID = m.ID
	target.Email = m.Email
	target.FirstName = m.FirstName
	target.MiddleName = m.MiddleName
	target.LastName = m.LastName
	target.Username = m.Username
	target.Password = m.Password
	target.DateRegistered = m.DateRegistered
	target.LastLogin = m.LastLogin
	target.Disabled = m.Disabled
	target.UUID = m.UUID
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// UserPost model info
// @Description UserPost type information
type UserPost struct {
	Email          *string    `gorm:"not null; unique; type:string;" json:"email,omitempty"`
	FirstName      *string    `gorm:"constraint:not null; type:string;" json:"first_name"`
	MiddleName     *string    `gorm:"constraint:not null; type:string;" json:"middle_name"`
	LastName       *string    `gorm:"constraint:not null; type:string;" json:"last_name"`
	Username       *string    `gorm:"not null; unique;" json:"username,omitempty"`
	Password       *string    `gorm:"not null;" json:"password,omitempty"`
	DateRegistered *time.Time `gorm:"constraint:not null; default:current_timestamp;" json:"date_registered,omitempty"`

	Disabled *bool `gorm:"default:true; constraint:not null;" json:"disabled"`
}

// UserGet model info
// @Description UserGet type information
type UserGet struct {
	ID             uint       `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	Email          string     `gorm:"not null; unique; type:string;" json:"email,omitempty"`
	FirstName      string     `gorm:"constraint:not null; type:string;" json:"first_name"`
	MiddleName     string     `gorm:"constraint:not null; type:string;" json:"middle_name"`
	LastName       string     `gorm:"constraint:not null; type:string;" json:"last_name"`
	Username       string     `gorm:"not null; unique;" json:"username,omitempty"`
	Password       string     `gorm:"not null;" json:"password,omitempty"`
	DateRegistered *time.Time `gorm:"constraint:not null; default:current_timestamp;" json:"date_registered,omitempty"`
	LastLogin      *time.Time `gorm:"constraint:not null;" json:"last_login,omitempty"`
	Disabled       *bool      `gorm:"default:true; constraint:not null;" json:"disabled"`
	UUID           string     `gorm:"constraint:not null; unique; type:string;" json:"uuid"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// UserPut model info
// @Description UserPut type information
type UserPut struct {
	Email *string `gorm:"not null; unique; type:string;" json:"email,omitempty" required:"false"`

	Username       *string    `gorm:"not null; unique;" json:"username,omitempty" required:"false"`
	Password       *string    `gorm:"not null;" json:"password,omitempty" required:"false"`
	DateRegistered *time.Time `gorm:"constraint:not null; default:current_timestamp;" json:"date_registered,omitempty" required:"false"`

	Disabled *bool `gorm:"default:true; constraint:not null;" json:"disabled" required:"false"`
}

// UserPatch model info
// @Description UserPatch type information
type UserPatch struct {
	Email          *string    `gorm:"not null; unique; type:string;" json:"email,omitempty" required:"false"`
	FirstName      *string    `gorm:"constraint:not null; type:string;" json:"first_name" required:"false"`
	MiddleName     *string    `gorm:"constraint:not null; type:string;" json:"middle_name" required:"false"`
	LastName       *string    `gorm:"constraint:not null; type:string;" json:"last_name" required:"false"`
	Username       *string    `gorm:"not null; unique;" json:"username,omitempty" required:"false"`
	Password       *string    `gorm:"not null;" json:"password,omitempty" required:"false"`
	DateRegistered *time.Time `gorm:"constraint:not null; default:current_timestamp;" json:"date_registered,omitempty" required:"false"`

	Disabled *bool `gorm:"default:true; constraint:not null;" json:"disabled" required:"false"`
}

// Define Generic Item Pool for single User responses
var UserPool = common.NewItemPool[User]()
var UserGetPool = common.NewItemPool[UserGet]()

// Define Generic Item Pool for UserGet (API Response)
var UserGetItemPool = common.NewItemPool[UserGet]()
var UserPostItemPool = common.NewItemPool[UserPost]()
var UserPatchItemPool = common.NewItemPool[UserPatch]()

// Define Generic Slice Pool for List responses
var UsersPool = common.NewSlicePool[UserGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *User) Reset()      { *u = User{} }
func (u *UserGet) Reset()   { *u = UserGet{} }
func (u *UserPost) Reset()  { *u = UserPost{} }
func (u *UserPatch) Reset() { *u = UserPatch{} }
