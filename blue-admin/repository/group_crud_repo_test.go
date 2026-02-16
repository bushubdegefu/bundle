package repository

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupGroupTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Group{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_ADMIN_DB_TYPE")
		os.Unsetenv("BLUE_ADMIN_SQLLITE_URI")
	}

	return repo, cleanup
}

func TestGroupRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupGroupTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	nameVal := "gpB1FEVX"
	descriptionVal := "NDcieFGW"
	activeVal := true

	post := &models.GroupPost{
		Name:        &nameVal,
		Description: &descriptionVal,
		Active:      boolPtr(activeVal),
	}

	// 2. Test CreateGroup
	out := &models.Group{}
	err := repo.CreateGroup(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneGroup
	getOut := &models.Group{}
	err = repo.GetOneGroup(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetGroupBy[Fields] (Dynamic methods)
	getByNameOut := &models.Group{}
	// Note: We use the value we just created
	err = repo.GetGroupByName(ctx, fmt.Sprintf("%v", out.Name), getByNameOut)
	if err != nil {
		t.Errorf("failed to get by name: %v", err)
	}

	// 5. Test GetGroups (List/Pagination/Search)
	listOut := make([]models.GroupGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)

	total, err := repo.GetGroups(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateGroup
	// Picking field Name for testing Update
	patchVal := "A7HXhxLB"

	patch := &models.GroupPatch{
		Name: &patchVal,
	}

	updateOut := &models.Group{}
	err = repo.UpdateGroup(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteGroup
	err = repo.DeleteGroup(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneGroup(ctx, idStr, &models.Group{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestGroupRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupGroupTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.GroupPost{
		{
			Name:        sPtr("KCtRs26f"),
			Description: sPtr("Zrr9KDFS"),
			Active:      boolPtr(true),
		},
		{
			Name:        sPtr("FTkzh353"),
			Description: sPtr("OrHWwyZY"),
			Active:      boolPtr(true),
		},
	}

	err := repo.BatchCreateGroups(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
