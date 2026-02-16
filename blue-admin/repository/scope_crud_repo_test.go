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

func setupScopeTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Scope{}); err != nil {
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

func TestScopeRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupScopeTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	nameVal := "C0kUK01c"
	descriptionVal := "9ASx4guf"
	activeVal := true

	post := &models.ScopePost{
		Name:        &nameVal,
		Description: &descriptionVal,
		Active:      boolPtr(activeVal),
	}

	// 2. Test CreateScope
	out := &models.Scope{}
	err := repo.CreateScope(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneScope
	getOut := &models.Scope{}
	err = repo.GetOneScope(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetScopeBy[Fields] (Dynamic methods)
	getByNameOut := &models.Scope{}
	// Note: We use the value we just created
	err = repo.GetScopeByName(ctx, fmt.Sprintf("%v", out.Name), getByNameOut)
	if err != nil {
		t.Errorf("failed to get by name: %v", err)
	}

	// 5. Test GetScopes (List/Pagination/Search)
	listOut := make([]models.ScopeGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)

	total, err := repo.GetScopes(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateScope
	// Picking field Name for testing Update
	patchVal := "ZKqxlC3Z"

	patch := &models.ScopePatch{
		Name: &patchVal,
	}

	updateOut := &models.Scope{}
	err = repo.UpdateScope(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteScope
	err = repo.DeleteScope(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneScope(ctx, idStr, &models.Scope{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestScopeRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupScopeTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.ScopePost{
		{
			Name:        sPtr("PJwZjcZC"),
			Description: sPtr("SRM8ykji"),
			Active:      boolPtr(true),
		},
		{
			Name:        sPtr("WLNnXK6q"),
			Description: sPtr("6bBMEbpL"),
			Active:      boolPtr(true),
		},
	}

	err := repo.BatchCreateScopes(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
