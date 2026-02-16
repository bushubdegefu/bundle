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

func setupStockMovementToStockTestRepo(t *testing.T) (*BlueInventoryRepository, func()) {
	os.Setenv("BLUE_INVENTORY_DB_TYPE", "sqlite")
	os.Setenv("BLUE_INVENTORY_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.StockMovement{}, &models.Stock{}); err != nil {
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

func TestBlueInventoryRepository_StockMovementToStock_Relationship(t *testing.T) {
	repo, cleanup := setupStockMovementToStockTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.StockMovementPost{
		StockID:       nil, // fallback
		ReferenceID:   nil, // fallback
		MovementType:  sPtr("aZ5zkkbr"),
		Quantity:      int64Ptr(901338),
		ReferenceType: sPtr("av48wOqJ"),
	}
	parentObj := &models.StockMovement{}
	if err := repo.CreateStockMovement(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent StockMovement: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.StockPost{
		ProductID:         nil,
		WarehouseID:       nil,
		AvailableQuantity: int64Ptr(503728),
		ReservedQuantity:  int64Ptr(188363),
	}
	fieldObj := &models.Stock{}
	if err := repo.CreateStock(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Stock: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddStockMovementToStock(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.StockGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetStockMovementStocks(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.StockGet
		if err := repo.GetAllStocksstockmovementDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveStockMovementFromStock(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
