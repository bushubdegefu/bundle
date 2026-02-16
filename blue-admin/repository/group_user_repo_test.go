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

func setupGroupToUserTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	// Initialize schema for both sides of the relationship
	if err := bundle.Gorm.AutoMigrate(&models.Group{}, &models.User{}); err != nil {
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

func TestBlueAdminRepository_GroupToUser_Relationship(t *testing.T) {
	repo, cleanup := setupGroupToUserTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Setup Seed Data - Create Parent
	parentPost := &models.GroupPost{
		Name:        sPtr("3QAVustu"),
		Description: sPtr("d3QthLyI"),
		Active:      boolPtr(false),
	}
	parentObj := &models.Group{}
	if err := repo.CreateGroup(ctx, parentPost, nil, parentObj); err != nil {
		t.Fatalf("failed to create parent Group: %v", err)
	}

	// 2. Setup Seed Data - Create Field (Child)
	fieldPost := &models.UserPost{
		Email:          sPtr("7oy108Qy"),
		FirstName:      sPtr("gKyhBpdn"),
		MiddleName:     sPtr("0ZIECZr9"),
		LastName:       sPtr("y31droHi"),
		Username:       sPtr("ogDo8r94"),
		Password:       sPtr("rWTPGTub"),
		DateRegistered: timePtr(parseTime("2026-02-14 19:43:35.73406661 +0300 EAT m=+262256.022935689")),
		Disabled:       boolPtr(true),
	}
	fieldObj := &models.User{}
	if err := repo.CreateUser(ctx, fieldPost, nil, fieldObj); err != nil {
		t.Fatalf("failed to create field User: %v", err)
	}

	pIDStr := strconv.Itoa(int(parentObj.ID))
	fIDStr := strconv.Itoa(int(fieldObj.ID))

	// 3. Test Add Relationship
	t.Run("AddRelationship", func(t *testing.T) {
		err := repo.AddGroupToUser(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to add relationship: %v", err)
		}
	})

	// 4. Test Get Relationship (Paginated)
	t.Run("GetRelationships", func(t *testing.T) {
		var results []models.UserGet
		pagination := models.Pagination{Page: 1, Size: 10}
		total, err := repo.GetGroupUsers(ctx, pIDStr, pagination, &results)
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
		err := repo.GetAllUsersgroupDoesNotHave(ctx, pIDStr, &missingResults)
		if err != nil {
			t.Fatalf("failed to get missing relationships: %v", err)
		}
	})

	// 6. Test Remove Relationship
	t.Run("RemoveRelationship", func(t *testing.T) {
		err := repo.RemoveGroupFromUser(ctx, pIDStr, fIDStr, nil)
		if err != nil {
			t.Fatalf("failed to remove relationship: %v", err)
		}
	})
}
