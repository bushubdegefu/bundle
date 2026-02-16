package models

import (
	"github.com/bushubdegefu/blue-bundle/common"
	"time"
)

// LedgerEntry Database model info
// @Description LedgerEntry type information
type LedgerEntry struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	JournalEntryID *uint64 `gorm:"not null" json:"journal_entry_id"`
	AccountCode    string  `gorm:"not null" json:"account_code"`
	Debit          float64 `gorm:"default:0" json:"debit"`
	Credit         float64 `gorm:"default:0" json:"credit"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

func (m *LedgerEntry) ToGet() *LedgerEntryGet {
	return &LedgerEntryGet{
		ID:             m.ID,
		JournalEntryID: m.JournalEntryID,
		AccountCode:    m.AccountCode,
		Debit:          m.Debit,
		Credit:         m.Credit,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func (m *LedgerEntry) CopyTo(target *LedgerEntryGet) {
	target.ID = m.ID
	target.JournalEntryID = m.JournalEntryID
	target.AccountCode = m.AccountCode
	target.Debit = m.Debit
	target.Credit = m.Credit
	target.CreatedAt = m.CreatedAt
	target.UpdatedAt = m.UpdatedAt
}

// LedgerEntryPost model info
// @Description LedgerEntryPost type information
type LedgerEntryPost struct {
	JournalEntryID *uint64  `gorm:"not null" json:"journal_entry_id"`
	AccountCode    *string  `gorm:"not null" json:"account_code"`
	Debit          *float64 `gorm:"default:0" json:"debit"`
	Credit         *float64 `gorm:"default:0" json:"credit"`
}

// LedgerEntryGet model info
// @Description LedgerEntryGet type information
type LedgerEntryGet struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	JournalEntryID *uint64 `gorm:"not null" json:"journal_entry_id"`
	AccountCode    string  `gorm:"not null" json:"account_code"`
	Debit          float64 `gorm:"default:0" json:"debit"`
	Credit         float64 `gorm:"default:0" json:"credit"`

	CreatedAt *time.Time `bson:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty"`
}

// LedgerEntryPut model info
// @Description LedgerEntryPut type information
type LedgerEntryPut struct {
	AccountCode *string  `gorm:"not null" json:"account_code" required:"false"`
	Debit       *float64 `gorm:"default:0" json:"debit" required:"false"`
	Credit      *float64 `gorm:"default:0" json:"credit" required:"false"`
}

// LedgerEntryPatch model info
// @Description LedgerEntryPatch type information
type LedgerEntryPatch struct {
	JournalEntryID **uint64 `gorm:"not null" json:"journal_entry_id" required:"false"`
	AccountCode    *string  `gorm:"not null" json:"account_code" required:"false"`
	Debit          *float64 `gorm:"default:0" json:"debit" required:"false"`
	Credit         *float64 `gorm:"default:0" json:"credit" required:"false"`
}

// Define Generic Item Pool for single User responses
var LedgerEntryPool = common.NewItemPool[LedgerEntry]()
var LedgerEntryGetPool = common.NewItemPool[LedgerEntryGet]()

// Define Generic Item Pool for UserGet (API Response)
var LedgerEntryGetItemPool = common.NewItemPool[LedgerEntryGet]()
var LedgerEntryPostItemPool = common.NewItemPool[LedgerEntryPost]()
var LedgerEntryPatchItemPool = common.NewItemPool[LedgerEntryPatch]()

// Define Generic Slice Pool for List responses
var LedgerEntrysPool = common.NewSlicePool[LedgerEntryGet](20)

// Also ensure every model has a Reset() method for the Generic Pool to work
func (u *LedgerEntry) Reset()      { *u = LedgerEntry{} }
func (u *LedgerEntryGet) Reset()   { *u = LedgerEntryGet{} }
func (u *LedgerEntryPost) Reset()  { *u = LedgerEntryPost{} }
func (u *LedgerEntryPatch) Reset() { *u = LedgerEntryPatch{} }
