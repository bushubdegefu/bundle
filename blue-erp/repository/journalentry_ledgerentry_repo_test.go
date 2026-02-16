package repository

import (
	"context"
	"os"
	"strconv"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupJournalEntryToLedgerEntryTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.JournalEntry{}, &models.LedgerEntry{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_ERP_DB_TYPE")
		os.Unsetenv("BLUE_ERP_SQLLITE_URI")
	}

	return repo, cleanup
}

func TestBlueErpRepository_JournalEntryToLedgerEntry_Relationship(t *testing.T) {
	repo, cleanup := setupJournalEntryToLedgerEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.JournalEntryPost{
		ReferenceNumber: sPtr("EcbcJXXK"),
		InvoiceID:       nil, // fallback
		DocumentType:    sPtr("2hJAR7BZ"),
		Status:          sPtr("1hQKKGZN"),
	}
	parentObj := &models.JournalEntry{}
	if err := repo.CreateJournalEntry(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent JournalEntry: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.LedgerEntryPost{
		JournalEntryID: nil,
		AccountCode:    sPtr("8Ltt1DFI"),
		Debit:          float64Ptr(75.39441586949226),
		Credit:         float64Ptr(188.11493826629922),
	}
	fieldObj := &models.LedgerEntry{}
	if err := repo.CreateLedgerEntry(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field LedgerEntry: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddJournalEntryToLedgerEntry(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.LedgerEntryGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetJournalEntryLedgerEntrys(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.LedgerEntryGet
		if err := repo.GetAllLedgerEntrysjournalentryDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveJournalEntryFromLedgerEntry(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
