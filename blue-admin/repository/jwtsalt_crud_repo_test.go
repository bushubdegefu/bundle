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

func setupJwtSaltTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.JwtSalt{}); err != nil {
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

func TestJwtSaltRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupJwtSaltTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	saltaVal := "KAGckPqI"
	saltbVal := "1TaUgw4C"

	post := &models.JwtSaltPost{
		SaltA: &saltaVal,
		SaltB: &saltbVal,
	}

	// 2. Test CreateJwtSalt
	out := &models.JwtSalt{}
	err := repo.CreateJwtSalt(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneJwtSalt
	getOut := &models.JwtSalt{}
	err = repo.GetOneJwtSalt(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetJwtSaltBy[Fields] (Dynamic methods)

	// 5. Test GetJwtSalts (List/Pagination/Search)
	listOut := make([]models.JwtSaltGet, 0)
	searchTerm := make(map[string]string)

	total, err := repo.GetJwtSalts(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateJwtSalt
	// Picking field SaltA for testing Update
	patchVal := "nCA5r2wh"

	patch := &models.JwtSaltPatch{
		SaltA: &patchVal,
	}

	updateOut := &models.JwtSalt{}
	err = repo.UpdateJwtSalt(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteJwtSalt
	err = repo.DeleteJwtSalt(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneJwtSalt(ctx, idStr, &models.JwtSalt{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestJwtSaltRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupJwtSaltTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.JwtSaltPost{
		{
			SaltA: sPtr("PeqqmkvB"),
			SaltB: sPtr("dgTVSRy8"),
		},
		{
			SaltA: sPtr("Ovk2eyGJ"),
			SaltB: sPtr("RRdSu6if"),
		},
	}

	err := repo.BatchCreateJwtSalts(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
