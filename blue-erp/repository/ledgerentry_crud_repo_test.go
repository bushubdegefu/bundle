package repository

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupLedgerEntryTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.LedgerEntry{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_ERP_DB_TYPE")
		os.Unsetenv("BLUE_ERP_SQLLITE_URI")
	}

	return repo, cleanup
}

// --- CRUD + Full Lifecycle Test ---
func TestLedgerEntryRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupLedgerEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	journalentryidVal := uint64Ptr(11315)
	accountcodeVal := "EzuqSMz2"
	debitVal := float64Ptr(135420)
	creditVal := float64Ptr(371077)

	// 2️⃣ Create Post object
	post := &models.LedgerEntryPost{
		JournalEntryID: journalentryidVal,
		AccountCode:    sPtr(accountcodeVal),
		Debit:          debitVal,
		Credit:         creditVal,
	}

	out := &models.LedgerEntry{}
	if err := repo.CreateLedgerEntry(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.LedgerEntry{}
	if err := repo.GetOneLedgerEntry(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.LedgerEntryGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["account_code"] = fmt.Sprintf("%v", out.AccountCode)
	total, err := repo.GetLedgerEntrys(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := uint64Ptr(179362)
	patch := &models.LedgerEntryPatch{
		JournalEntryID: &patchVal,
	}
	updateOut := &models.LedgerEntry{}
	if err := repo.UpdateLedgerEntry(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteLedgerEntry(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestLedgerEntryRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupLedgerEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.LedgerEntryPost{ // generate 2 items
		{
			JournalEntryID: uint64Ptr(617679),
			AccountCode:    sPtr("LWnC8Joj"),
			Debit:          float64Ptr(200022),
			Credit:         float64Ptr(497331),
		}, // generate 2 items
		{
			JournalEntryID: uint64Ptr(907553),
			AccountCode:    sPtr("rfKVovQG"),
			Debit:          float64Ptr(289249),
			Credit:         float64Ptr(254983),
		},
	}

	if err := repo.BatchCreateLedgerEntrys(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
