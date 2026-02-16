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

func setupOrderItemTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.OrderItem{}); err != nil {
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
func TestOrderItemRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupOrderItemTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	orderidVal := uint64Ptr(375383)
	productidVal := uint64Ptr(531529)
	skuVal := "lAvyS4y0"
	namesnapshotVal := "Cl3Ox59p"
	quantityVal := intPtr(211092)
	unitpriceVal := float64Ptr(96161)
	taxamountVal := float64Ptr(923974)
	discountamountVal := float64Ptr(53053)
	totalamountVal := float64Ptr(103467)

	// 2️⃣ Create Post object
	post := &models.OrderItemPost{
		OrderID:        orderidVal,
		ProductID:      productidVal,
		SKU:            sPtr(skuVal),
		NameSnapshot:   sPtr(namesnapshotVal),
		Quantity:       quantityVal,
		UnitPrice:      unitpriceVal,
		TaxAmount:      taxamountVal,
		DiscountAmount: discountamountVal,
		TotalAmount:    totalamountVal,
	}

	out := &models.OrderItem{}
	if err := repo.CreateOrderItem(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.OrderItem{}
	if err := repo.GetOneOrderItem(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.OrderItemGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["order_id"] = fmt.Sprintf("%v", out.OrderID)
	total, err := repo.GetOrderItems(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := uint64Ptr(782777)
	patch := &models.OrderItemPatch{
		OrderID: &patchVal,
	}
	updateOut := &models.OrderItem{}
	if err := repo.UpdateOrderItem(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteOrderItem(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestOrderItemRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupOrderItemTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.OrderItemPost{ // generate 2 items
		{
			OrderID:        uint64Ptr(522933),
			ProductID:      uint64Ptr(635275),
			SKU:            sPtr("Aefr0Bvf"),
			NameSnapshot:   sPtr("BcP8MkC3"),
			Quantity:       intPtr(525696),
			UnitPrice:      float64Ptr(114759),
			TaxAmount:      float64Ptr(382153),
			DiscountAmount: float64Ptr(929834),
			TotalAmount:    float64Ptr(819024),
		}, // generate 2 items
		{
			OrderID:        uint64Ptr(577748),
			ProductID:      uint64Ptr(842898),
			SKU:            sPtr("Hv2xUgGR"),
			NameSnapshot:   sPtr("Uj4nle0b"),
			Quantity:       intPtr(438556),
			UnitPrice:      float64Ptr(966887),
			TaxAmount:      float64Ptr(33375),
			DiscountAmount: float64Ptr(964238),
			TotalAmount:    float64Ptr(380247),
		},
	}

	if err := repo.BatchCreateOrderItems(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
