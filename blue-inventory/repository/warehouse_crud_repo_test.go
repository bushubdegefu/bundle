package repository

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupWarehouseTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Warehouse{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_INVENTORY_DB_TYPE")
		os.Unsetenv("BLUE_INVENTORY_SQLLITE_URI")
	}

	return repo, cleanup
}

// --- CRUD + Full Lifecycle Test ---
func TestWarehouseRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupWarehouseTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	nameVal := "Wv3W6Fca"
	locationVal := "DRazhgXY"

	// 2️⃣ Create Post object
	post := &models.WarehousePost{
		Name:     sPtr(nameVal),
		Location: sPtr(locationVal),
	}

	out := &models.Warehouse{}
	if err := repo.CreateWarehouse(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Warehouse{}
	if err := repo.GetOneWarehouse(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.WarehouseGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)
	total, err := repo.GetWarehouses(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "3bJPsT3R"
	patch := &models.WarehousePatch{
		Name: &patchVal,
	}
	updateOut := &models.Warehouse{}
	if err := repo.UpdateWarehouse(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteWarehouse(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestWarehouseRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupWarehouseTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.WarehousePost{ // generate 2 items
		{
			Name:     sPtr("8zPCYemX"),
			Location: sPtr("IJYUA1Rd"),
		}, // generate 2 items
		{
			Name:     sPtr("RfPlTqor"),
			Location: sPtr("4xxE5NsE"),
		},
	}

	if err := repo.BatchCreateWarehouses(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
