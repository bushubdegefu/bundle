package repository

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupOrderTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Order{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_OMS_DB_TYPE")
		os.Unsetenv("BLUE_OMS_SQLLITE_URI")
	}

	return repo, cleanup
}

// --- CRUD + Full Lifecycle Test ---
func TestOrderRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	ordernumberVal := "Ebxy0g9a"
	customeridVal := uint64Ptr(553428)
	statusVal := "A19JLt7o"
	paymentstatusVal := "TpHJDUF1"
	fulfillmentstatusVal := "LE30yRRM"
	currencyVal := "F4dNcyz3"
	subtotalamountVal := float64Ptr(234328)
	taxamountVal := float64Ptr(137609)
	shippingamountVal := float64Ptr(902590)
	discountamountVal := float64Ptr(478327)
	totalamountVal := float64Ptr(934090)

	// 2️⃣ Create Post object
	post := &models.OrderPost{
		OrderNumber:       sPtr(ordernumberVal),
		CustomerID:        customeridVal,
		Status:            sPtr(statusVal),
		PaymentStatus:     sPtr(paymentstatusVal),
		FulfillmentStatus: sPtr(fulfillmentstatusVal),
		Currency:          sPtr(currencyVal),
		SubtotalAmount:    subtotalamountVal,
		TaxAmount:         taxamountVal,
		ShippingAmount:    shippingamountVal,
		DiscountAmount:    discountamountVal,
		TotalAmount:       totalamountVal,
	}

	out := &models.Order{}
	if err := repo.CreateOrder(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Order{}
	if err := repo.GetOneOrder(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.OrderGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["order_number"] = fmt.Sprintf("%v", out.OrderNumber)
	total, err := repo.GetOrders(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "cWkUIyQk"
	patch := &models.OrderPatch{
		Status: &patchVal,
	}
	updateOut := &models.Order{}
	if err := repo.UpdateOrder(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteOrder(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestOrderRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupOrderTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.OrderPost{ // generate 2 items
		{
			OrderNumber:       sPtr("GOJRxhQ9"),
			CustomerID:        uint64Ptr(549027),
			Status:            sPtr("AGOVxUwt"),
			PaymentStatus:     sPtr("iJ7sKZYe"),
			FulfillmentStatus: sPtr("QSwy6G8S"),
			Currency:          sPtr("WdigwGih"),
			SubtotalAmount:    float64Ptr(586065),
			TaxAmount:         float64Ptr(467120),
			ShippingAmount:    float64Ptr(788541),
			DiscountAmount:    float64Ptr(495056),
			TotalAmount:       float64Ptr(795032),
		}, // generate 2 items
		{
			OrderNumber:       sPtr("GmazKrOd"),
			CustomerID:        uint64Ptr(774653),
			Status:            sPtr("4aa0GvJV"),
			PaymentStatus:     sPtr("AkYw65MV"),
			FulfillmentStatus: sPtr("vcnzLJRT"),
			Currency:          sPtr("VBc6d1zo"),
			SubtotalAmount:    float64Ptr(989177),
			TaxAmount:         float64Ptr(143290),
			ShippingAmount:    float64Ptr(14293),
			DiscountAmount:    float64Ptr(28835),
			TotalAmount:       float64Ptr(734197),
		},
	}

	if err := repo.BatchCreateOrders(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
