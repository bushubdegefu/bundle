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

func setupPaymentToOrderTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Payment{}, &models.Order{}); err != nil {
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

func TestBlueOmsRepository_PaymentToOrder_Relationship(t *testing.T) {
	repo, cleanup := setupPaymentToOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Create Parent
	parentPost := &models.PaymentPost{
		OrderID:           nil, // fallback
		Provider:          sPtr("BIUTfNuQ"),
		ProviderPaymentID: sPtr("sOaFQ6u8"),
		Amount:            float64Ptr(620.4967322822936),
		Status:            sPtr("p9HzfOBE"),
	}
	parentObj := &models.Payment{}
	if err := repo.CreatePayment(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Payment: %v", err)
	}

	// 2️⃣ Create Field / Child
	fieldPost := &models.OrderPost{
		OrderNumber:       sPtr("TP8QckjI"),
		CustomerID:        nil,
		Status:            sPtr("YKDi18tD"),
		PaymentStatus:     sPtr("2gWx4OnZ"),
		FulfillmentStatus: sPtr("4Bsf0ZwJ"),
		Currency:          sPtr("gF8PPPrm"),
		SubtotalAmount:    float64Ptr(568.9605769102546),
		TaxAmount:         float64Ptr(381.7199945334001),
		ShippingAmount:    float64Ptr(288.6509208966172),
		DiscountAmount:    float64Ptr(382.8701232026608),
		TotalAmount:       float64Ptr(451.64399405427366),
	}
	fieldObj := &models.Order{}
	if err := repo.CreateOrder(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Order: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3️⃣ Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		if err := repo.AddPaymentToOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4️⃣ Get Relationship
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.OrderGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetPaymentOrders(ctx, pIDStr, pagination, &results)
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
		if err := repo.GetAllOrderspaymentDoesNotHave(ctx, pIDStr, &missing); err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6️⃣ Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		if err := repo.RemovePaymentFromOrder(ctx, pIDStr, fIDStr, nil); err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
