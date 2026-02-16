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

func setupResourceTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.Resource{}); err != nil {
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

func TestResourceRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupResourceTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	nameVal := "f8drkHc6"
	routepathVal := "w1jKCpi8"
	methodVal := "UuPf6Wn1"
	descriptionVal := "4JfOmRuz"

	post := &models.ResourcePost{
		Name:        &nameVal,
		RoutePath:   &routepathVal,
		Method:      &methodVal,
		Description: &descriptionVal,
	}

	// 2. Test CreateResource
	out := &models.Resource{}
	err := repo.CreateResource(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneResource
	getOut := &models.Resource{}
	err = repo.GetOneResource(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetResourceBy[Fields] (Dynamic methods)
	getByNameOut := &models.Resource{}
	// Note: We use the value we just created
	err = repo.GetResourceByName(ctx, fmt.Sprintf("%v", out.Name), getByNameOut)
	if err != nil {
		t.Errorf("failed to get by name: %v", err)
	}

	// 5. Test GetResources (List/Pagination/Search)
	listOut := make([]models.ResourceGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)

	total, err := repo.GetResources(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateResource
	// Picking field Name for testing Update
	patchVal := "0k1Sw6U1"

	patch := &models.ResourcePatch{
		Name: &patchVal,
	}

	updateOut := &models.Resource{}
	err = repo.UpdateResource(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteResource
	err = repo.DeleteResource(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneResource(ctx, idStr, &models.Resource{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestResourceRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupResourceTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.ResourcePost{
		{
			Name:        sPtr("NEPmb6hU"),
			RoutePath:   sPtr("e08v6DsT"),
			Method:      sPtr("Er2wr5U6"),
			Description: sPtr("xFevI1Hj"),
		},
		{
			Name:        sPtr("S3Pf5mCU"),
			RoutePath:   sPtr("SxhiR9dh"),
			Method:      sPtr("XXKljqI9"),
			Description: sPtr("vQ99pjQq"),
		},
	}

	err := repo.BatchCreateResources(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
