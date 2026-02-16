package repository

import (
	"context"
	"os"
	"strconv"
	"testing"

	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/cache"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
)

func setupScopeToResourceTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.Scope{}, &models.Resource{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}

	cacheSvc, _ := cache.NewCacheService(cfg)
	repo := InitRepository(bundle, cacheSvc, cfg)

	cleanup := func() {
		os.Unsetenv("BLUE_ADMIN_DB_TYPE")
		os.Unsetenv("BLUE_ADMIN_SQLLITE_URI")
	}

	return repo, cleanup
}

func TestBlueAdminRepository_ScopeToResource_Relationship(t *testing.T) {
	repo, cleanup := setupScopeToResourceTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.ScopePost{
		Name:        sPtr("LIEcxzR9"),
		Description: sPtr("mdlBHPFU"),
		Active:      boolPtr(true),
	}
	parentObj := &models.Scope{}
	if err := repo.CreateScope(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Scope: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.ResourcePost{
		Name:        sPtr("AUPDaZF8"),
		RoutePath:   sPtr("k5udjURF"),
		Method:      sPtr("W1uTGsxr"),
		Description: sPtr("sNjtCmt0"),
	}
	fieldObj := &models.Resource{}
	if err := repo.CreateResource(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Resource: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddScopeToResource(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.ResourceGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetScopeResources(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected at least 1 relationship, got %d", total)
		}
	})

	// 5. Test Get Missing Relationships
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missingResults []models.ResourceGet
		err := repo.GetAllResourcesscopeDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveScopeFromResource(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
