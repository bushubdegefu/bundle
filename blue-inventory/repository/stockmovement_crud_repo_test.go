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

func setupStockMovementTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.StockMovement{}); err != nil {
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
func TestStockMovementRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupStockMovementTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	stockidVal := uint64Ptr(636811)
	referenceidVal := uint64Ptr(392079)
	movementtypeVal := "lFDAuZVc"
	quantityVal := int64Ptr(850366)
	referencetypeVal := "pWoEI3KH"

	// 2️⃣ Create Post object
	post := &models.StockMovementPost{
		StockID:       stockidVal,
		ReferenceID:   referenceidVal,
		MovementType:  sPtr(movementtypeVal),
		Quantity:      quantityVal,
		ReferenceType: sPtr(referencetypeVal),
	}

	out := &models.StockMovement{}
	if err := repo.CreateStockMovement(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.StockMovement{}
	if err := repo.GetOneStockMovement(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.StockMovementGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["reference_type"] = fmt.Sprintf("%v", out.ReferenceType)
	total, err := repo.GetStockMovements(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "KAAcayjk"
	patch := &models.StockMovementPatch{
		MovementType: &patchVal,
	}
	updateOut := &models.StockMovement{}
	if err := repo.UpdateStockMovement(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteStockMovement(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestStockMovementRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupStockMovementTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.StockMovementPost{ // generate 2 items
		{
			StockID:       uint64Ptr(612094),
			ReferenceID:   uint64Ptr(415440),
			MovementType:  sPtr("F4PBPEVe"),
			Quantity:      int64Ptr(386586),
			ReferenceType: sPtr("hmWdaeO7"),
		}, // generate 2 items
		{
			StockID:       uint64Ptr(858941),
			ReferenceID:   uint64Ptr(637793),
			MovementType:  sPtr("aKZFlHqJ"),
			Quantity:      int64Ptr(887503),
			ReferenceType: sPtr("hoyeDnyC"),
		},
	}

	if err := repo.BatchCreateStockMovements(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
