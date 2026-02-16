package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// JwtSalt Database model info
// @Description JwtSalt type information
type JwtSalt struct {
	ID    uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	SaltA string `gorm:"not null; unique;" json:"salt_a,omitempty"`
	SaltB string `gorm:"not null; unique;" json:"salt_b,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *JwtSalt) ToGet() *JwtSaltGet {
	return &JwtSaltGet{
		ID:        m.ID,
		SaltA:     m.SaltA,
		SaltB:     m.SaltB,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (m *JwtSalt) CopyTo(target *JwtSaltGet) {
	target.ID = m.ID
	target.SaltA = m.SaltA
	target.SaltB = m.SaltB
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// JwtSaltPost model info
// @Description JwtSaltPost type information
type JwtSaltPost struct {
	SaltA *string `gorm:"not null; unique;" json:"salt_a,omitempty"`
	SaltB *string `gorm:"not null; unique;" json:"salt_b,omitempty"`
}

// JwtSaltGet model info
// @Description JwtSaltGet type information
type JwtSaltGet struct {
	ID    uint   `gorm:"primaryKey;autoIncrement:true" json:"id,omitempty"`
	SaltA string `gorm:"not null; unique;" json:"salt_a,omitempty"`
	SaltB string `gorm:"not null; unique;" json:"salt_b,omitempty"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// JwtSaltPut model info
// @Description JwtSaltPut type information
type JwtSaltPut struct {
	SaltA *string `gorm:"not null; unique;" json:"salt_a,omitempty" required:"false"`
	SaltB *string `gorm:"not null; unique;" json:"salt_b,omitempty" required:"false"`
}

// JwtSaltPatch model info
// @Description JwtSaltPatch type information
type JwtSaltPatch struct {
	SaltA *string `gorm:"not null; unique;" json:"salt_a,omitempty" required:"false"`
	SaltB *string `gorm:"not null; unique;" json:"salt_b,omitempty" required:"false"`
}

// Define Generic Item Pool for single User responses
var JwtSaltPool = common.NewItemPool[JwtSalt]()
var JwtSaltGetPool = common.NewItemPool[JwtSaltGet]()

// Define Generic Item Pool for UserGet (API Response)
var JwtSaltGetItemPool = common.NewItemPool[JwtSaltGet]()
var JwtSaltPostItemPool = common.NewItemPool[JwtSaltPost]()
var JwtSaltPatchItemPool = common.NewItemPool[JwtSaltPatch]()

// Define Generic Slice Pool for List responses
var JwtSaltsPool = common.NewSlicePool[JwtSaltGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *JwtSalt) Reset()      { *u = JwtSalt{} }
func (u *JwtSaltGet) Reset()   { *u = JwtSaltGet{} }
func (u *JwtSaltPost) Reset()  { *u = JwtSaltPost{} }
func (u *JwtSaltPatch) Reset() { *u = JwtSaltPatch{} }
