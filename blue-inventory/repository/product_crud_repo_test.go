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

func setupProductTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Product{}); err != nil {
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
func TestProductRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupProductTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	skuVal := "tZcSbvkz"
	nameVal := "emR0mK9N"
	descriptionVal := "cv6qeg8I"
	safetystockVal := uint64Ptr(752517)
	activeVal := false

	// 2️⃣ Create Post object
	post := &models.ProductPost{
		SKU:         sPtr(skuVal),
		Name:        sPtr(nameVal),
		Description: sPtr(descriptionVal),
		SafetyStock: safetystockVal,
		Active:      boolPtr(activeVal),
	}

	out := &models.Product{}
	if err := repo.CreateProduct(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Product{}
	if err := repo.GetOneProduct(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.ProductGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["sku"] = fmt.Sprintf("%v", out.SKU)
	total, err := repo.GetProducts(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "YKk4cmmn"
	patch := &models.ProductPatch{
		SKU: &patchVal,
	}
	updateOut := &models.Product{}
	if err := repo.UpdateProduct(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteProduct(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestProductRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupProductTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.ProductPost{ // generate 2 items
		{
			SKU:         sPtr("fiAdJS6y"),
			Name:        sPtr("Hfj0nQ9r"),
			Description: sPtr("LDHCULWI"),
			SafetyStock: uint64Ptr(709343),
			Active:      boolPtr(true),
		}, // generate 2 items
		{
			SKU:         sPtr("CeDlTPNe"),
			Name:        sPtr("xyZEFnEK"),
			Description: sPtr("FJXIJ3PK"),
			SafetyStock: uint64Ptr(513025),
			Active:      boolPtr(false),
		},
	}

	if err := repo.BatchCreateProducts(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
