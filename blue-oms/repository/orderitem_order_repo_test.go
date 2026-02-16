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

func setupOrderItemToOrderTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.OrderItem{}, &models.Order{}); err != nil {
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

func TestBlueOmsRepository_OrderItemToOrder_Relationship(t *testing.T) {
	repo, cleanup := setupOrderItemToOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.OrderItemPost{
		OrderID:        nil, // fallback
		ProductID:      nil, // fallback
		SKU:            sPtr("ihkJgBzZ"),
		NameSnapshot:   sPtr("fNLjQPD0"),
		Quantity:       nil, // fallback
		UnitPrice:      float64Ptr(317.0458046979618),
		TaxAmount:      float64Ptr(51.61537574081998),
		DiscountAmount: float64Ptr(294.06747837612943),
		TotalAmount:    float64Ptr(353.21774318192945),
	}
	parentObj := &models.OrderItem{}
	if err := repo.CreateOrderItem(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent OrderItem: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.OrderPost{
		OrderNumber:       sPtr("otEKL1iW"),
		CustomerID:        nil,
		Status:            sPtr("6XsZjSaA"),
		PaymentStatus:     sPtr("r4jHqIgS"),
		FulfillmentStatus: sPtr("W06eXlFn"),
		Currency:          sPtr("ePRJaVQ4"),
		SubtotalAmount:    float64Ptr(482.88628750531745),
		TaxAmount:         float64Ptr(237.107749204849),
		ShippingAmount:    float64Ptr(598.7336263714793),
		DiscountAmount:    float64Ptr(500.43188813009255),
		TotalAmount:       float64Ptr(370.7842106697913),
	}
	fieldObj := &models.Order{}
	if err := repo.CreateOrder(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Order: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddOrderItemToOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.OrderGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetOrderItemOrders(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.OrderGet
		if err := repo.GetAllOrdersorderitemDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveOrderItemFromOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
