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

func setupCustomerTestRepo(t *testing.T) (*BlueErpRepository, func()) {
	os.Setenv("BLUE_ERP_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ERP_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_erp", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Customer{}); err != nil {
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
func TestCustomerRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupCustomerTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	nameVal := "Q8GZAd63"
	emailVal := "YrD3L87J"
	phoneVal := "mLeRIVyN"

	// 2️⃣ Create Post object
	post := &models.CustomerPost{
		Name:  sPtr(nameVal),
		Email: sPtr(emailVal),
		Phone: sPtr(phoneVal),
	}

	out := &models.Customer{}
	if err := repo.CreateCustomer(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Customer{}
	if err := repo.GetOneCustomer(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.CustomerGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)
	total, err := repo.GetCustomers(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "oXZYpDqj"
	patch := &models.CustomerPatch{
		Name: &patchVal,
	}
	updateOut := &models.Customer{}
	if err := repo.UpdateCustomer(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteCustomer(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestCustomerRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupCustomerTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.CustomerPost{ // generate 2 items
		{
			Name:  sPtr("IBkEwx7B"),
			Email: sPtr("4SXz1KUQ"),
			Phone: sPtr("KnrzQsTE"),
		}, // generate 2 items
		{
			Name:  sPtr("iWsAj21m"),
			Email: sPtr("LAYzXzzr"),
			Phone: sPtr("0j7P0I9y"),
		},
	}

	if err := repo.BatchCreateCustomers(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
