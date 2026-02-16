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

func setupInvoiceTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Invoice{}); err != nil {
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
func TestInvoiceRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupInvoiceTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	invoicenumberVal := "uG3gbcEC"
	customeridVal := uint64Ptr(704569)
	totalamountVal := float64Ptr(868258)
	statusVal := "gguTSSBC"

	// 2️⃣ Create Post object
	post := &models.InvoicePost{
		InvoiceNumber: sPtr(invoicenumberVal),
		CustomerID:    customeridVal,
		TotalAmount:   totalamountVal,
		Status:        sPtr(statusVal),
	}

	out := &models.Invoice{}
	if err := repo.CreateInvoice(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Invoice{}
	if err := repo.GetOneInvoice(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.InvoiceGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["invoice_number"] = fmt.Sprintf("%v", out.InvoiceNumber)
	total, err := repo.GetInvoices(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := float64(60.331808)
	patch := &models.InvoicePatch{
		TotalAmount: &patchVal,
	}
	updateOut := &models.Invoice{}
	if err := repo.UpdateInvoice(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteInvoice(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestInvoiceRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupInvoiceTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.InvoicePost{ // generate 2 items
		{
			InvoiceNumber: sPtr("dfbdtshY"),
			CustomerID:    uint64Ptr(483891),
			TotalAmount:   float64Ptr(671799),
			Status:        sPtr("fs1cur70"),
		}, // generate 2 items
		{
			InvoiceNumber: sPtr("FzbyvJBd"),
			CustomerID:    uint64Ptr(399430),
			TotalAmount:   float64Ptr(978261),
			Status:        sPtr("wefQQReH"),
		},
	}

	if err := repo.BatchCreateInvoices(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
