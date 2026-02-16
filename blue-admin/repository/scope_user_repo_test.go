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

func setupScopeToUserTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.Scope{}, &models.User{}); err != nil {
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

func TestBlueAdminRepository_ScopeToUser_Relationship(t *testing.T) {
	repo, cleanup := setupScopeToUserTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.ScopePost{
		Name:        sPtr("keWt7VkT"),
		Description: sPtr("NXlHcppw"),
		Active:      boolPtr(true),
	}
	parentObj := &models.Scope{}
	if err := repo.CreateScope(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Scope: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.UserPost{
		Email:          sPtr("rEODHWo0"),
		FirstName:      sPtr("DalFSzNE"),
		MiddleName:     sPtr("qlYqFt6g"),
		LastName:       sPtr("MiaVsLoJ"),
		Username:       sPtr("hdf9wHlk"),
		Password:       sPtr("S76y6qSu"),
		DateRegistered: timePtr(parseTime("2026-02-15 17:35:23.740095744 +0300 EAT m=+340964.028964808")),
		Disabled:       boolPtr(false),
	}
	fieldObj := &models.User{}
	if err := repo.CreateUser(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field User: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddScopeToUser(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.UserGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetScopeUsers(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected at least 1 relationship, got %d", total)
		}
	})

	// 5. Test Get Missing Relationships
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missingResults []models.UserGet
		err := repo.GetAllUsersscopeDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveScopeFromUser(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
