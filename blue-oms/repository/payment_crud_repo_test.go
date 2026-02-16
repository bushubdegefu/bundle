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

func setupPaymentTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Payment{}); err != nil {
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
func TestPaymentRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupPaymentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	orderidVal := uint64Ptr(978259)
	providerVal := "0gotHIKW"
	providerpaymentidVal := "eIxTLBcX"
	amountVal := float64Ptr(718766)
	statusVal := "1vkEfnSr"

	// 2️⃣ Create Post object
	post := &models.PaymentPost{
		OrderID:           orderidVal,
		Provider:          sPtr(providerVal),
		ProviderPaymentID: sPtr(providerpaymentidVal),
		Amount:            amountVal,
		Status:            sPtr(statusVal),
	}

	out := &models.Payment{}
	if err := repo.CreatePayment(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Payment{}
	if err := repo.GetOnePayment(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.PaymentGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["order_id"] = fmt.Sprintf("%v", out.OrderID)
	total, err := repo.GetPayments(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "qoDXFIs4"
	patch := &models.PaymentPatch{
		Provider: &patchVal,
	}
	updateOut := &models.Payment{}
	if err := repo.UpdatePayment(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeletePayment(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestPaymentRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupPaymentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.PaymentPost{ // generate 2 items
		{
			OrderID:           uint64Ptr(521648),
			Provider:          sPtr("SXoXzKeN"),
			ProviderPaymentID: sPtr("FztKrwS9"),
			Amount:            float64Ptr(54756),
			Status:            sPtr("uxlhO9hP"),
		}, // generate 2 items
		{
			OrderID:           uint64Ptr(192645),
			Provider:          sPtr("TWZKVcuT"),
			ProviderPaymentID: sPtr("TKtZ4yDI"),
			Amount:            float64Ptr(329083),
			Status:            sPtr("AamaurLp"),
		},
	}

	if err := repo.BatchCreatePayments(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
