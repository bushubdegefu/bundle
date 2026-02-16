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

func setupUserToScopeTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.User{}, &models.Scope{}); err != nil {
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

func TestBlueAdminRepository_UserToScope_Relationship(t *testing.T) {
	repo, cleanup := setupUserToScopeTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.UserPost{
		Email:          sPtr("vT0z8NY6"),
		FirstName:      sPtr("pscdc7zg"),
		MiddleName:     sPtr("gHE3iUvp"),
		LastName:       sPtr("O86AeEgl"),
		Username:       sPtr("ZlFR5gRl"),
		Password:       sPtr("v1CVmNXY"),
		DateRegistered: timePtr(parseTime("2026-02-18 00:19:32.73749761 +0300 EAT m=+538013.026366690")),
		Disabled:       boolPtr(false),
	}
	parentObj := &models.User{}
	if err := repo.CreateUser(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent User: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.ScopePost{
		Name:        sPtr("1L46m0t1"),
		Description: sPtr("hJ4zdmnv"),
		Active:      boolPtr(false),
	}
	fieldObj := &models.Scope{}
	if err := repo.CreateScope(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Scope: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddUserToScope(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.ScopeGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetUserScopes(ctx, pIDStr, pagination, &results)
		if err != nil {
			t.Fatalf("failed to get relationships: %v", err)
		}
		if total == 0 {
			t.Errorf("expected at least 1 relationship, got %d", total)
		}
	})

	// 5. Test Get Missing Relationships
	t.Run("GetMissingRelationships", func(t *testing.T) {
		var missingResults []models.ScopeGet
		err := repo.GetAllScopesuserDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveUserFromScope(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
