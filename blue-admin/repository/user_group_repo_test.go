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

func setupUserToGroupTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.User{}, &models.Group{}); err != nil {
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

func TestBlueAdminRepository_UserToGroup_Relationship(t *testing.T) {
	repo, cleanup := setupUserToGroupTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.UserPost{
		Email:          sPtr("0Gr2EyDv"),
		FirstName:      sPtr("0IR7N3tf"),
		MiddleName:     sPtr("tb9n6c0j"),
		LastName:       sPtr("TaBiuMdY"),
		Username:       sPtr("e4aA7C8l"),
		Password:       sPtr("FSh6WnjI"),
		DateRegistered: timePtr(parseTime("2026-02-16 00:27:41.736556776 +0300 EAT m=+365702.025425854")),
		Disabled:       boolPtr(true),
	}
	parentObj := &models.User{}
	if err := repo.CreateUser(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent User: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.GroupPost{
		Name:        sPtr("gmNuLfhu"),
		Description: sPtr("QwsjgzKO"),
		Active:      boolPtr(true),
	}
	fieldObj := &models.Group{}
	if err := repo.CreateGroup(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field Group: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddUserToGroup(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.GroupGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetUserGroups(ctx, pIDStr, pagination, &results)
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
		err := repo.GetAllGroupsuserDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveUserFromGroup(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
