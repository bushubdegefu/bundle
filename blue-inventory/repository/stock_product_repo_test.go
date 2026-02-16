package repository

import (
	"context"
	"os"
	"strconv"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupStockToProductTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Stock{}, &models.Product{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_INVENTORY_DB_TYPE")
		os.Unsetenv("BLUE_INVENTORY_SQLLITE_URI")
	}

	return repo, cleanup
}

func TestBlueInventoryRepository_StockToProduct_Relationship(t *testing.T) {
	repo, cleanup := setupStockToProductTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.StockPost{
		ProductID:         nil, // fallback
		WarehouseID:       nil, // fallback
		AvailableQuantity: int64Ptr(243155),
		ReservedQuantity:  int64Ptr(296608),
	}
	parentObj := &models.Stock{}
	if err := repo.CreateStock(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Stock: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.ProductPost{
		SKU:         sPtr("lQiRz38C"),
		Name:        sPtr("sgGkYn9Z"),
		Description: sPtr("U1T6NcWX"),
		SafetyStock: nil,
		Active:      boolPtr(true),
	}
	fieldObj := &models.Product{}
	if err := repo.CreateProduct(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Product: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddStockToProduct(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.ProductGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetStockProducts(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.ProductGet
		if err := repo.GetAllProductsstockDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveStockFromProduct(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
