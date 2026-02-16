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

func setupInvoiceLineTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.InvoiceLine{}); err != nil {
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
func TestInvoiceLineRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupInvoiceLineTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	invoiceidVal := uint64Ptr(913821)
	descriptionVal := "0zsv6lEj"
	quantityVal := intPtr(623323)
	unitpriceVal := float64Ptr(404860)

	// 2️⃣ Create Post object
	post := &models.InvoiceLinePost{
		InvoiceID:   invoiceidVal,
		Description: sPtr(descriptionVal),
		Quantity:    quantityVal,
		UnitPrice:   unitpriceVal,
	}

	out := &models.InvoiceLine{}
	if err := repo.CreateInvoiceLine(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.InvoiceLine{}
	if err := repo.GetOneInvoiceLine(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.InvoiceLineGet, 0)
	searchTerm := make(map[string]string)
	total, err := repo.GetInvoiceLines(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := uint64Ptr(827046)
	patch := &models.InvoiceLinePatch{
		InvoiceID: &patchVal,
	}
	updateOut := &models.InvoiceLine{}
	if err := repo.UpdateInvoiceLine(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteInvoiceLine(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestInvoiceLineRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupInvoiceLineTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.InvoiceLinePost{ // generate 2 items
		{
			InvoiceID:   uint64Ptr(387251),
			Description: sPtr("6gJfbnEf"),
			Quantity:    intPtr(972588),
			UnitPrice:   float64Ptr(138819),
		}, // generate 2 items
		{
			InvoiceID:   uint64Ptr(103981),
			Description: sPtr("u3OgUC8j"),
			Quantity:    intPtr(606757),
			UnitPrice:   float64Ptr(559635),
		},
	}

	if err := repo.BatchCreateInvoiceLines(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
