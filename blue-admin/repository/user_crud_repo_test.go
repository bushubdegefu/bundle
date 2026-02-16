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

func setupUserTestRepo(t *testing.T) (*BlueAdminRepository, func()) {
	os.Setenv("BLUE_ADMIN_DB_TYPE", "sqlite")
	os.Setenv("BLUE_ADMIN_SQLLITE_URI", ":memory:")

	cfg, _ := configs.NewEnvConfig()
	logger := logs.NewZapLogger()

	bundle, err := database.ReturnSession("blue_admin", cfg, logger)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	if err := bundle.Gorm.AutoMigrate(&models.User{}); err != nil {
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

func TestUserRepo_FullLifecycle(t *testing.T) {
	repo, cleanup := setupUserTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Prepare dynamic values for Creation
	emailVal := "JHMlJO5S"
	firstnameVal := "vi5tRaSN"
	middlenameVal := "Nrn4Fvyj"
	lastnameVal := "uhozUtVm"
	usernameVal := "7Wj2aaJC"
	passwordVal := "Iu1MlJ5Z"
	dateregisteredVal := "2026-02-11 20:37:37.725442491 +0300 EAT m=+6298.014311572"
	disabledVal := false

	post := &models.UserPost{
		Email:          &emailVal,
		FirstName:      &firstnameVal,
		MiddleName:     &middlenameVal,
		LastName:       &lastnameVal,
		Username:       &usernameVal,
		Password:       &passwordVal,
		DateRegistered: timePtr(parseTime(dateregisteredVal)),
		Disabled:       boolPtr(disabledVal),
	}

	// 2. Test CreateUser
	out := &models.User{}
	err := repo.CreateUser(ctx, post, nil, out)
	if err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Convert ID to string for subsequent method calls
	idStr := fmt.Sprintf("%v", out.ID)

	// 3. Test GetOneUser
	getOut := &models.User{}
	err = repo.GetOneUser(ctx, idStr, getOut)
	if err != nil {
		t.Fatalf("failed to get one: %v", err)
	}

	// 4. Test GetUserBy[Fields] (Dynamic methods)
	getByUsernameOut := &models.User{}
	// Note: We use the value we just created
	err = repo.GetUserByUsername(ctx, fmt.Sprintf("%v", out.Username), getByUsernameOut)
	if err != nil {
		t.Errorf("failed to get by username: %v", err)
	}
	getByEmailOut := &models.User{}
	// Note: We use the value we just created
	err = repo.GetUserByEmail(ctx, fmt.Sprintf("%v", out.Email), getByEmailOut)
	if err != nil {
		t.Errorf("failed to get by email: %v", err)
	}
	getByUuidOut := &models.User{}
	// Note: We use the value we just created
	err = repo.GetUserByUuid(ctx, fmt.Sprintf("%v", out.UUID), getByUuidOut)
	if err != nil {
		t.Errorf("failed to get by uuid: %v", err)
	}

	// 5. Test GetUsers (List/Pagination/Search)
	listOut := make([]models.UserGet, 0)
	searchTerm := make(map[string]string)
	searchTerm["username"] = fmt.Sprintf("%v", out.Username)

	total, err := repo.GetUsers(ctx, models.Pagination{Page: 1, Size: 10}, searchTerm, &listOut)
	if err != nil {
		t.Fatalf("failed to get list: %v", err)
	}
	if total == 0 {
		t.Errorf("expected count > 0, got %d", total)
	}

	// 6. Test UpdateUser
	// Picking field Email for testing Update
	patchVal := "wl07Ofzm"

	patch := &models.UserPatch{
		Email: &patchVal,
	}

	updateOut := &models.User{}
	err = repo.UpdateUser(ctx, idStr, patch, nil, updateOut)
	if err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// 7. Test DeleteUser
	err = repo.DeleteUser(ctx, idStr, nil)
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	// Verify deletion via GetOne
	err = repo.GetOneUser(ctx, idStr, &models.User{})
	if err == nil {
		t.Error("expected error fetching deleted record, got nil")
	}
}

func TestUserRepo_BatchCreate(t *testing.T) {
	repo, cleanup := setupUserTestRepo(t)
	defer cleanup()

	ctx := context.Background()

	batchItems := []models.UserPost{
		{
			Email:          sPtr("wmPzDAet"),
			FirstName:      sPtr("t9f2Lx5E"),
			MiddleName:     sPtr("U6yucPE8"),
			LastName:       sPtr("5hQzdjXH"),
			Username:       sPtr("Xbvdmnzp"),
			Password:       sPtr("FbAMmOHh"),
			DateRegistered: timePtr(parseTime("2026-02-12 20:02:21.72586915 +0300 EAT m=+90582.014738216")),
			Disabled:       boolPtr(true),
		},
		{
			Email:          sPtr("MdSFvoeR"),
			FirstName:      sPtr("V87ShImR"),
			MiddleName:     sPtr("7FGdv4MX"),
			LastName:       sPtr("nun4UX3Y"),
			Username:       sPtr("GBauBmIa"),
			Password:       sPtr("D8jdLaQ9"),
			DateRegistered: timePtr(parseTime("2026-02-16 14:59:37.72595884 +0300 EAT m=+418018.014827906")),
			Disabled:       boolPtr(true),
		},
	}

	err := repo.BatchCreateUsers(ctx, batchItems, nil)
	if err != nil {
		t.Fatalf("failed to batch create: %v", err)
	}
}
