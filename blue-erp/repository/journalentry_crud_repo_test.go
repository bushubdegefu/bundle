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

func setupJournalEntryTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.JournalEntry{}); err != nil {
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
func TestJournalEntryRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupJournalEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	referencenumberVal := "fCCcQi2I"
	invoiceidVal := uint64Ptr(601800)
	documenttypeVal := "JKoJzuTC"
	statusVal := "UuhRII9V"

	// 2️⃣ Create Post object
	post := &models.JournalEntryPost{
		ReferenceNumber: sPtr(referencenumberVal),
		InvoiceID:       invoiceidVal,
		DocumentType:    sPtr(documenttypeVal),
		Status:          sPtr(statusVal),
	}

	out := &models.JournalEntry{}
	if err := repo.CreateJournalEntry(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.JournalEntry{}
	if err := repo.GetOneJournalEntry(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.JournalEntryGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["reference_number"] = fmt.Sprintf("%v", out.ReferenceNumber)
	total, err := repo.GetJournalEntrys(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "Cdhvmgvj"
	patch := &models.JournalEntryPatch{
		ReferenceNumber: &patchVal,
	}
	updateOut := &models.JournalEntry{}
	if err := repo.UpdateJournalEntry(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteJournalEntry(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestJournalEntryRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupJournalEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.JournalEntryPost{ // generate 2 items
		{
			ReferenceNumber: sPtr("QUC2zl7w"),
			InvoiceID:       uint64Ptr(119866),
			DocumentType:    sPtr("t6XppJkH"),
			Status:          sPtr("yoFLpUsE"),
		}, // generate 2 items
		{
			ReferenceNumber: sPtr("TLiotnMW"),
			InvoiceID:       uint64Ptr(856083),
			DocumentType:    sPtr("zM6ujR9W"),
			Status:          sPtr("g7wkFbBX"),
		},
	}

	if err := repo.BatchCreateJournalEntrys(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
