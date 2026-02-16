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

func setupInvoiceToJournalEntryTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Invoice{}, &models.JournalEntry{}); err != nil {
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

func TestBlueErpRepository_InvoiceToJournalEntry_Relationship(t *testing.T) {
	repo, cleanup := setupInvoiceToJournalEntryTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.InvoicePost{
		InvoiceNumber: sPtr("txKQpPog"),
		CustomerID:    nil, // fallback
		TotalAmount:   float64Ptr(103.28049501371832),
		Status:        sPtr("vpXsTeJ3"),
	}
	parentObj := &models.Invoice{}
	if err := repo.CreateInvoice(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Invoice: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.JournalEntryPost{
		ReferenceNumber: sPtr("a8eauvEf"),
		InvoiceID:       nil,
		DocumentType:    sPtr("diBISCoJ"),
		Status:          sPtr("w3IB6TpH"),
	}
	fieldObj := &models.JournalEntry{}
	if err := repo.CreateJournalEntry(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field JournalEntry: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddInvoiceToJournalEntry(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.JournalEntryGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetInvoiceJournalEntrys(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.JournalEntryGet
		if err := repo.GetAllJournalEntrysinvoiceDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveInvoiceFromJournalEntry(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
