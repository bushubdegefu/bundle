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

func setupShipmentToOrderTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Shipment{}, &models.Order{}); err != nil {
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

func TestBlueOmsRepository_ShipmentToOrder_Relationship(t *testing.T) {
	repo, cleanup := setupShipmentToOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.ShipmentPost{
		OrderID:        nil, // fallback
		WarehouseID:    nil, // fallback
		Carrier:        sPtr("gkUecjG5"),
		TrackingNumber: sPtr("VSXH6DSh"),
		Status:         sPtr("MyD05cVX"),
	}
	parentObj := &models.Shipment{}
	if err := repo.CreateShipment(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Shipment: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.OrderPost{
		OrderNumber:       sPtr("IyNPEax3"),
		CustomerID:        nil,
		Status:            sPtr("61KdblsU"),
		PaymentStatus:     sPtr("QPVvtSDS"),
		FulfillmentStatus: sPtr("bnwzY0Mr"),
		Currency:          sPtr("ZPyznQmX"),
		SubtotalAmount:    float64Ptr(213.03297902570745),
		TaxAmount:         float64Ptr(745.958273362583),
		ShippingAmount:    float64Ptr(637.0006995988895),
		DiscountAmount:    float64Ptr(632.6315435436901),
		TotalAmount:       float64Ptr(556.464057122359),
	}
	fieldObj := &models.Order{}
	if err := repo.CreateOrder(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Order: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddShipmentToOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.OrderGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetShipmentOrders(ctx, pIDStr, pagination, &results)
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
		if err := repo.GetAllOrdersshipmentDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveShipmentFromOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
