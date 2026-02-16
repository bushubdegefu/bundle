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

func setupAppTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.App{}); err != nil {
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

func TestAppRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupAppTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	nameVal := "hc3CcNjC"
	redirecturlVal := "rsw2rnPy"
	swaggerurlVal := "VQzqQSRh"
	redirectonVal := false
	activeVal := false
	descriptionVal := "Z3fE3KjB"

	post := &models.AppPost{
		Name:        &nameVal,
		RedirectURL: &redirecturlVal,
		SwaggerURL:  &swaggerurlVal,
		RedirectON:  boolPtr(redirectonVal),
		Active:      boolPtr(activeVal),
		Description: &descriptionVal,
	}

	// 2. Test CreateApp
	out := &models.App{}
	err := repo.CreateApp(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneApp
	getOut := &models.App{}
	err = repo.GetOneApp(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetAppBy[Fields] (Dynamic methods)
	getByNameOut := &models.App{}
	// Note: We use the value we just created
	err = repo.GetAppByName(ctx, fmt.Sprintf("%v", out.Name), getByNameOut)
	if err != nil {
		t.Errorf("failed to get by name: %v", err)
	}
	getByUuidOut := &models.App{}
	// Note: We use the value we just created
	err = repo.GetAppByUuid(ctx, fmt.Sprintf("%v", out.UUID), getByUuidOut)
	if err != nil {
		t.Errorf("failed to get by uuid: %v", err)
	}

	// 5. Test GetApps (List/Pagination/Search)
	listOut := make([]models.AppGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["name"] = fmt.Sprintf("%v", out.Name)

	total, err := repo.GetApps(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateApp
	// Picking field Name for testing Update
	patchVal := "ocG2MmNK"

	patch := &models.AppPatch{
		Name: &patchVal,
	}

	updateOut := &models.App{}
	err = repo.UpdateApp(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteApp
	err = repo.DeleteApp(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneApp(ctx, idStr, &models.App{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestAppRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupAppTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.AppPost{
		{
			Name:        sPtr("zC3BkZ5n"),
			RedirectURL: sPtr("yRHwp1Hw"),
			SwaggerURL:  sPtr("GWv14LeA"),
			RedirectON:  boolPtr(false),
			Active:      boolPtr(false),
			Description: sPtr("H88sbj3G"),
		},
		{
			Name:        sPtr("aMnjAxrN"),
			RedirectURL: sPtr("DMpj6B1n"),
			SwaggerURL:  sPtr("mxl95t8t"),
			RedirectON:  boolPtr(false),
			Active:      boolPtr(true),
			Description: sPtr("KEpDPsfP"),
		},
	}

	err := repo.BatchCreateApps(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
