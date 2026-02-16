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

func setupStockTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Stock{}); err != nil {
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
func TestStockRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupStockTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	productidVal := uint64Ptr(71211)
	warehouseidVal := uint64Ptr(972774)
	availablequantityVal := int64Ptr(639582)
	reservedquantityVal := int64Ptr(313900)

	// 2️⃣ Create Post object
	post := &models.StockPost{
		ProductID:         productidVal,
		WarehouseID:       warehouseidVal,
		AvailableQuantity: availablequantityVal,
		ReservedQuantity:  reservedquantityVal,
	}

	out := &models.Stock{}
	if err := repo.CreateStock(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Stock{}
	if err := repo.GetOneStock(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.StockGet, 0)
	searchTerm := make(map[string]string)
	total, err := repo.GetStocks(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := int64(136)
	patch := &models.StockPatch{
		AvailableQuantity: &patchVal,
	}
	updateOut := &models.Stock{}
	if err := repo.UpdateStock(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteStock(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestStockRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupStockTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.StockPost{ // generate 2 items
		{
			ProductID:         uint64Ptr(355644),
			WarehouseID:       uint64Ptr(947688),
			AvailableQuantity: int64Ptr(742084),
			ReservedQuantity:  int64Ptr(786331),
		}, // generate 2 items
		{
			ProductID:         uint64Ptr(214068),
			WarehouseID:       uint64Ptr(378937),
			AvailableQuantity: int64Ptr(41657),
			ReservedQuantity:  int64Ptr(313386),
		},
	}

	if err := repo.BatchCreateStocks(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
