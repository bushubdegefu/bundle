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

func setupShipmentTestRepo(t *testing.T) (*BlueOmsRepository, func()) {
	os.Setenv("BLUE_OMS_DB_TYPE", "sqlite")
	os.Setenv("BLUE_OMS_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_oms", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Shipment{}); err != nil {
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
func TestShipmentRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupShipmentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1️⃣ Prepare field values dynamically
	orderidVal := uint64Ptr(433571)
	warehouseidVal := uint64Ptr(937949)
	carrierVal := "UOWgTIKG"
	trackingnumberVal := "LdU8rXoV"
	statusVal := "HQbnGRMS"

	// 2️⃣ Create Post object
	post := &models.ShipmentPost{
		OrderID:        orderidVal,
		WarehouseID:    warehouseidVal,
		Carrier:        sPtr(carrierVal),
		TrackingNumber: sPtr(trackingnumberVal),
		Status:         sPtr(statusVal),
	}

	out := &models.Shipment{}
	if err := repo.CreateShipment(ctx, post, nil, out); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for further calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3️⃣ Test GetOne
	getOut := &models.Shipment{}
	if err := repo.GetOneShipment(ctx, idStr, getOut); err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4️⃣ Test List / GetByFields
	listOut := make([]models.ShipmentGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["order_id"] = fmt.Sprintf("%v", out.OrderID)
	total, err := repo.GetShipments(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 5️⃣ Test Update (pick first patchable field)
	patchVal := "h1EzSMUD"
	patch := &models.ShipmentPatch{
		Carrier: &patchVal,
	}
	updateOut := &models.Shipment{}
	if err := repo.UpdateShipment(ctx, idStr, patch, nil, updateOut); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 6️⃣ Test Delete
	if err := repo.DeleteShipment(ctx, idStr, nil); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
}

// --- Batch Create ---
func TestShipmentRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupShipmentTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.ShipmentPost{ // generate 2 items
		{
			OrderID:        uint64Ptr(396013),
			WarehouseID:    uint64Ptr(638540),
			Carrier:        sPtr("1QpWRdks"),
			TrackingNumber: sPtr("UHpzQx8R"),
			Status:         sPtr("lanFufxj"),
		}, // generate 2 items
		{
			OrderID:        uint64Ptr(868670),
			WarehouseID:    uint64Ptr(960506),
			Carrier:        sPtr("215XAGy3"),
			TrackingNumber: sPtr("aTisrbBc"),
			Status:         sPtr("r57A8sZh"),
		},
	}

	if err := repo.BatchCreateShipments(ctx, batchItems, nil); err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
