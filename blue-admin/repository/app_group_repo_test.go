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

func setupAppToGroupTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.App{}, &models.Group{}); err != nil {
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

func TestBlueAdminRepository_AppToGroup_Relationship(t *testing.T) {
	repo, cleanup := setupAppToGroupTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.AppPost{
		Name:        sPtr("JXhjQx8a"),
		RedirectURL: sPtr("8ftU5MpB"),
		SwaggerURL:  sPtr("ZkeWzQOI"),
		RedirectON:  boolPtr(true),
		Active:      boolPtr(true),
		Description: sPtr("CYPabnvQ"),
	}
	parentObj := &models.App{}
	if err := repo.CreateApp(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent App: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.GroupPost{
		Name:        sPtr("Q4maAJAR"),
		Description: sPtr("SyKp8d2d"),
		Active:      boolPtr(false),
	}
	fieldObj := &models.Group{}
	if err := repo.CreateGroup(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Group: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddAppToGroup(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.GroupGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetAppGroups(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected at least 1 relationship, got %d", total)
		}
	})

	// 5. Test Get Missing Relationships
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missingResults []models.GroupGet
		err := repo.GetAllGroupsappDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveAppFromGroup(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
