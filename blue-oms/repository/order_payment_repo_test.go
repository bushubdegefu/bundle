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

func setupOrderToPaymentTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Order{}, &models.Payment{}); err != nil {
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

func TestBlueOmsRepository_OrderToPayment_Relationship(t *testing.T) {
	repo, cleanup := setupOrderToPaymentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.OrderPost{
		OrderNumber:       sPtr("rFh3Fxv7"),
		CustomerID:        nil, // fallback
		Status:            sPtr("A5QO14rN"),
		PaymentStatus:     sPtr("YIgxEArG"),
		FulfillmentStatus: sPtr("Sp7Q6QlI"),
		Currency:          sPtr("SQJ6snsb"),
		SubtotalAmount:    float64Ptr(370.2734100128757),
		TaxAmount:         float64Ptr(21.573421742416734),
		ShippingAmount:    float64Ptr(774.9819871635813),
		DiscountAmount:    float64Ptr(466.0930600119584),
		TotalAmount:       float64Ptr(712.2654929357101),
	}
	parentObj := &models.Order{}
	if err := repo.CreateOrder(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Order: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.PaymentPost{
		OrderID:           nil,
		Provider:          sPtr("noC8CZwo"),
		ProviderPaymentID: sPtr("SLfEXDQN"),
		Amount:            float64Ptr(475.9223225407328),
		Status:            sPtr("chcOWXi2"),
	}
	fieldObj := &models.Payment{}
	if err := repo.CreatePayment(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Payment: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddOrderToPayment(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.PaymentGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetOrderPayments(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected >=1 relationship, got %d", total)
		}
	})

	// 5️⃣ Get Missing
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missing []models.PaymentGet
		if err := repo.GetAllPaymentsorderDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemoveOrderFromPayment(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
