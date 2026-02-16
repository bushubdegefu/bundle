package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// Customer Database model info
// @Description Customer type information
type Customer struct {
	ID    uint64 `gorm:"primaryKey" json:"id"`
	UUID  string `gorm:"not null;unique" json:"uuid"`
	Name  string `gorm:"not null" json:"name"`
	Email string `gorm:"not null" json:"email"`
	Phone string `gorm:"not null" json:"phone"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *Customer) ToGet() *CustomerGet {
	return &CustomerGet{
		ID:        m.ID,
		UUID:      m.UUID,
		Name:      m.Name,
		Email:     m.Email,
		Phone:     m.Phone,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (m *Customer) CopyTo(target *CustomerGet) {
	target.ID = m.ID
	target.UUID = m.UUID
	target.Name = m.Name
	target.Email = m.Email
	target.Phone = m.Phone
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// CustomerPost model info
// @Description CustomerPost type information
type CustomerPost struct {
	Name  *string `gorm:"not null" json:"name"`
	Email *string `gorm:"not null" json:"email"`
	Phone *string `gorm:"not null" json:"phone"`
}

// CustomerGet model info
// @Description CustomerGet type information
type CustomerGet struct {
	ID    uint64 `gorm:"primaryKey" json:"id"`
	UUID  string `gorm:"not null;unique" json:"uuid"`
	Name  string `gorm:"not null" json:"name"`
	Email string `gorm:"not null" json:"email"`
	Phone string `gorm:"not null" json:"phone"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// CustomerPut model info
// @Description CustomerPut type information
type CustomerPut struct {
	Name  *string `gorm:"not null" json:"name" required:"false"`
	Email *string `gorm:"not null" json:"email" required:"false"`
	Phone *string `gorm:"not null" json:"phone" required:"false"`
}

// CustomerPatch model info
// @Description CustomerPatch type information
type CustomerPatch struct {
	Name  *string `gorm:"not null" json:"name" required:"false"`
	Email *string `gorm:"not null" json:"email" required:"false"`
	Phone *string `gorm:"not null" json:"phone" required:"false"`
}

// Define Generic Item Pool for single User responses
var CustomerPool = common.NewItemPool[Customer]()
var CustomerGetPool = common.NewItemPool[CustomerGet]()

// Define Generic Item Pool for UserGet (API Response)
var CustomerGetItemPool = common.NewItemPool[CustomerGet]()
var CustomerPostItemPool = common.NewItemPool[CustomerPost]()
var CustomerPatchItemPool = common.NewItemPool[CustomerPatch]()

// Define Generic Slice Pool for List responses
var CustomersPool = common.NewSlicePool[CustomerGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *Customer) Reset()      { *u = Customer{} }
func (u *CustomerGet) Reset()   { *u = CustomerGet{} }
func (u *CustomerPost) Reset()  { *u = CustomerPost{} }
func (u *CustomerPatch) Reset() { *u = CustomerPatch{} }
