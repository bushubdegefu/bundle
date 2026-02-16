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

func setupOrderToShipmentTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Order{}, &models.Shipment{}); err != nil {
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

func TestBlueOmsRepository_OrderToShipment_Relationship(t *testing.T) {
	repo, cleanup := setupOrderToShipmentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.OrderPost{
		OrderNumber:       sPtr("iAi5qa9K"),
		CustomerID:        nil, // fallback
		Status:            sPtr("ylGG5OVm"),
		PaymentStatus:     sPtr("mjoFqbYu"),
		FulfillmentStatus: sPtr("NzQiHrsd"),
		Currency:          sPtr("6elmvsoJ"),
		SubtotalAmount:    float64Ptr(777.3401015540404),
		TaxAmount:         float64Ptr(634.608689388413),
		ShippingAmount:    float64Ptr(812.4385033536162),
		DiscountAmount:    float64Ptr(942.9996355035685),
		TotalAmount:       float64Ptr(630.0294810916412),
	}
	parentObj := &models.Order{}
	if err := repo.CreateOrder(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Order: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.ShipmentPost{
		OrderID:        nil,
		WarehouseID:    nil,
		Carrier:        sPtr("vd3vyOJT"),
		TrackingNumber: sPtr("iI5rt9Pm"),
		Status:         sPtr("KLTn6ES1"),
	}
	fieldObj := &models.Shipment{}
	if err := repo.CreateShipment(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Shipment: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddOrderToShipment(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.ShipmentGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetOrderShipments(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.ShipmentGet
		if err := repo.GetAllShipmentsorderDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveOrderFromShipment(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
