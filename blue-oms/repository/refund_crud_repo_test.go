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

func setupRefundTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Refund{}); err != nil {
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
func TestRefundRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupRefundTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	orderidVal := uint64Ptr(696116)
	paymentidVal := uint64Ptr(216273)
	amountVal := float64Ptr(864363)
	reasonVal := "PM51VNFt"
	statusVal := "Rmcb4lyA"

	// 2️⃣ Create Post object
	post := &models.RefundPost{
		OrderID:   orderidVal,
		PaymentID: paymentidVal,
		Amount:    amountVal,
		Reason:    sPtr(reasonVal),
		Status:    sPtr(statusVal),
	}

	out := &models.Refund{}
	if err := repo.CreateRefund(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Refund{}
	if err := repo.GetOneRefund(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.RefundGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["order_id"] = fmt.Sprintf("%v", out.OrderID)
	total, err := repo.GetRefunds(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := uint64Ptr(402046)
	patch := &models.RefundPatch{
		PaymentID: &patchVal,
	}
	updateOut := &models.Refund{}
	if err := repo.UpdateRefund(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteRefund(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestRefundRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupRefundTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.RefundPost{ // generate 2 items
		{
			OrderID:   uint64Ptr(171381),
			PaymentID: uint64Ptr(460746),
			Amount:    float64Ptr(703074),
			Reason:    sPtr("I3ev2wFW"),
			Status:    sPtr("Pxm8lOBb"),
		}, // generate 2 items
		{
			OrderID:   uint64Ptr(854505),
			PaymentID: uint64Ptr(701235),
			Amount:    float64Ptr(982116),
			Reason:    sPtr("EjpzlNaG"),
			Status:    sPtr("uTWJ8nhg"),
		},
	}

	if err := repo.BatchCreateRefunds(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
