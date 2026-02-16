package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// JournalEntry Database model info
// @Description JournalEntry type information
type JournalEntry struct {
	ID              uint64  `gorm:"primaryKey" json:"id"`
	ReferenceNumber string  `gorm:"not null;unique" json:"reference_number"`
	InvoiceID       *uint64 `json:"invoice_id"`
	DocumentType    string  `gorm:"not null" json:"document_type"`
	Status          string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *JournalEntry) ToGet() *JournalEntryGet {
	return &JournalEntryGet{
		ID:              m.ID,
		ReferenceNumber: m.ReferenceNumber,
		InvoiceID:       m.InvoiceID,
		DocumentType:    m.DocumentType,
		Status:          m.Status,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

func (m *JournalEntry) CopyTo(target *JournalEntryGet) {
	target.ID = m.ID
	target.ReferenceNumber = m.ReferenceNumber
	target.InvoiceID = m.InvoiceID
	target.DocumentType = m.DocumentType
	target.Status = m.Status
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// JournalEntryPost model info
// @Description JournalEntryPost type information
type JournalEntryPost struct {
	ReferenceNumber *string `gorm:"not null;unique" json:"reference_number"`
	InvoiceID       *uint64 `json:"invoice_id"`
	DocumentType    *string `gorm:"not null" json:"document_type"`
	Status          *string `gorm:"not null" json:"status"`
}

// JournalEntryGet model info
// @Description JournalEntryGet type information
type JournalEntryGet struct {
	ID              uint64  `gorm:"primaryKey" json:"id"`
	ReferenceNumber string  `gorm:"not null;unique" json:"reference_number"`
	InvoiceID       *uint64 `json:"invoice_id"`
	DocumentType    string  `gorm:"not null" json:"document_type"`
	Status          string  `gorm:"not null" json:"status"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// JournalEntryPut model info
// @Description JournalEntryPut type information
type JournalEntryPut struct {
	DocumentType *string `gorm:"not null" json:"document_type" required:"false"`
	Status       *string `gorm:"not null" json:"status" required:"false"`
}

// JournalEntryPatch model info
// @Description JournalEntryPatch type information
type JournalEntryPatch struct {
	ReferenceNumber *string  `gorm:"not null;unique" json:"reference_number" required:"false"`
	InvoiceID       **uint64 `json:"invoice_id" required:"false"`
	DocumentType    *string  `gorm:"not null" json:"document_type" required:"false"`
	Status          *string  `gorm:"not null" json:"status" required:"false"`
}

// Define Generic Item Pool for single User responses
var JournalEntryPool = common.NewItemPool[JournalEntry]()
var JournalEntryGetPool = common.NewItemPool[JournalEntryGet]()

// Define Generic Item Pool for UserGet (API Response)
var JournalEntryGetItemPool = common.NewItemPool[JournalEntryGet]()
var JournalEntryPostItemPool = common.NewItemPool[JournalEntryPost]()
var JournalEntryPatchItemPool = common.NewItemPool[JournalEntryPatch]()

// Define Generic Slice Pool for List responses
var JournalEntrysPool = common.NewSlicePool[JournalEntryGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *JournalEntry) Reset()      { *u = JournalEntry{} }
func (u *JournalEntryGet) Reset()   { *u = JournalEntryGet{} }
func (u *JournalEntryPost) Reset()  { *u = JournalEntryPost{} }
func (u *JournalEntryPatch) Reset() { *u = JournalEntryPatch{} }
