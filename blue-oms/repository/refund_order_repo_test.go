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

func setupRefundToOrderTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Refund{}, &models.Order{}); err != nil {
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

func TestBlueOmsRepository_RefundToOrder_Relationship(t *testing.T) {
	repo, cleanup := setupRefundToOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.RefundPost{
		OrderID:   nil, // fallback
		PaymentID: nil, // fallback
		Amount:    float64Ptr(358.63822056968087),
		Reason:    sPtr("gNXBIpJB"),
		Status:    sPtr("y6LYkRzb"),
	}
	parentObj := &models.Refund{}
	if err := repo.CreateRefund(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Refund: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.OrderPost{
		OrderNumber:       sPtr("sja7EfS8"),
		CustomerID:        nil,
		Status:            sPtr("je9HExOC"),
		PaymentStatus:     sPtr("gPnnkLSW"),
		FulfillmentStatus: sPtr("YcQXNANe"),
		Currency:          sPtr("8LTcEVxV"),
		SubtotalAmount:    float64Ptr(869.727908129753),
		TaxAmount:         float64Ptr(667.8073320884125),
		ShippingAmount:    float64Ptr(257.2760824782777),
		DiscountAmount:    float64Ptr(579.5694850541239),
		TotalAmount:       float64Ptr(162.6168523610413),
	}
	fieldObj := &models.Order{}
	if err := repo.CreateOrder(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Order: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddRefundToOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.OrderGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetRefundOrders(ctx, pIDStr, pagination, &results)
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
		if err := repo.GetAllOrdersrefundDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveRefundFromOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
