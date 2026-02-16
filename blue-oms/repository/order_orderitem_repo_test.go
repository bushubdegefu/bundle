package repository

import (
	"context"
	"os"
	"strconv"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupOrderToOrderItemTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Order{}, &models.OrderItem{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_OMS_DB_TYPE")
		os.Unsetenv("BLUE_OMS_SQLLITE_URI")
	}

	return repo, cleanup
}

func TestBlueOmsRepository_OrderToOrderItem_Relationship(t *testing.T) {
	repo, cleanup := setupOrderToOrderItemTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.OrderPost{
		OrderNumber:       sPtr("obgFXhoc"),
		CustomerID:        nil, // fallback
		Status:            sPtr("xWpL4nrO"),
		PaymentStatus:     sPtr("xie2v24L"),
		FulfillmentStatus: sPtr("a2H6HW4D"),
		Currency:          sPtr("QRLMh27b"),
		SubtotalAmount:    float64Ptr(58.8088907641356),
		TaxAmount:         float64Ptr(135.60819394280279),
		ShippingAmount:    float64Ptr(159.5310576459804),
		DiscountAmount:    float64Ptr(996.265231815688),
		TotalAmount:       float64Ptr(64.63899419694201),
	}
	parentObj := &models.Order{}
	if err := repo.CreateOrder(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Order: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.OrderItemPost{
		OrderID:        nil,
		ProductID:      nil,
		SKU:            sPtr("kFu092si"),
		NameSnapshot:   sPtr("zIHa56NQ"),
		Quantity:       nil,
		UnitPrice:      float64Ptr(764.1407368898829),
		TaxAmount:      float64Ptr(454.24608743441974),
		DiscountAmount: float64Ptr(473.3669812017298),
		TotalAmount:    float64Ptr(220.85866804174083),
	}
	fieldObj := &models.OrderItem{}
	if err := repo.CreateOrderItem(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field OrderItem: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddOrderToOrderItem(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.OrderItemGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetOrderOrderItems(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.OrderItemGet
		if err := repo.GetAllOrderItemsorderDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveOrderFromOrderItem(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
