package models

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

func BoolPtr(b bool) *bool {
	return &b
}

func TimePtr(b time.Time) *time.Time {
	return &b
}

func StrPtr(t time.Time) *string {
	s := t.Format(time.RFC3339) // e.g., "2026-01-27T14:45:00Z"
	return &s
}

func InitDatabase(test_flag bool, cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection Opened to Database")

	// ✅ Enable foreign keys (only needed for SQLite)
	if cfg.Get(fmt.Sprintf("%v_DB_TYPE", strings.ToUpper("blue_admin"))) == "sqlite" {
		if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
			log.Fatalf("Failed to enable foreign keys: %v", err)
		}
		fmt.Println("Foreign keys enabled for SQLite")
	}

	if err := db.AutoMigrate(
		&Group{},
		&App{},
		&User{},
		&Scope{},
		&Resource{},
		&JwtSalt{},
	); err != nil {
		log.Fatalln(err)
	}
	fmt.Println("Database Migrated")

}

func CleanDatabase(test_flag bool, cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err == nil {
		fmt.Println("Connection Opened to Database")
		fmt.Println("Dropping Models if Exist")
		err := db.Migrator().DropTable(
			&Group{},
			&App{},
			&User{},
			&Scope{},
			&Resource{},
			&JwtSalt{},
		)
		if err != nil {
			fmt.Println("Error dropping tables:", err)
		}
		fmt.Println("Database Cleaned")
	} else {
		panic(err)
	}
}

func CreateSuperUser(cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	// Create the superuser
	// hashedPassword := HashFunc("default@123",cfg)
	hashedPassword, _ := HashPassword("default@123")
	uuid_uuid, _ := uuid.NewV7()

	user := &User{
		Email:          "superuser@mail.com",
		FirstName:      "Super",
		MiddleName:     "Admin",
		LastName:       "User",
		Username:       "superuser",
		Password:       hashedPassword,
		DateRegistered: TimePtr(time.Now()),
		Disabled:       BoolPtr(false),
		UUID:           uuid_uuid.String(),
		CreatedAt:      TimePtr(time.Now()),
	}

	// Insert the user into the database
	if err := db.Create(user).Error; err != nil {
		fmt.Printf("failed to create superuser: %v\n", err)
	}
	db.Commit()
	fmt.Println("Superuser created successfully")

}

func ResourceMigration(cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}

	// ########################
	uuid_uuid, _ := uuid.NewV7()
	apps := []App{
		{
			Name:        "blue-admin",
			UUID:        uuid_uuid.String(),
			RedirectURL: "/admin/login",
			RedirectON:  BoolPtr(false),
			SwaggerURL:  "blue_admin",
			Description: "blue-admin Description",
			Active:      BoolPtr(true),
		},
	}

	groups := []Group{
		{
			Name:        "blue-admin-superadmin",
			Description: "blue-admin superuser role",
			Active:      BoolPtr(true),
		},
	}

	scopes := []Scope{
		{
			Name:        "blue-admin-group:read",
			Description: "blue-admin Read group",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-group:create",
			Description: "blue-admin Create group",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-group:update",
			Description: "blue-admin Update group",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-group:delete",
			Description: "blue-admin Delete group",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-app:read",
			Description: "blue-admin Read app",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-app:create",
			Description: "blue-admin Create app",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-app:update",
			Description: "blue-admin Update app",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-app:delete",
			Description: "blue-admin Delete app",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-user:read",
			Description: "blue-admin Read user",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-user:create",
			Description: "blue-admin Create user",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-user:update",
			Description: "blue-admin Update user",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-user:delete",
			Description: "blue-admin Delete user",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-scope:read",
			Description: "blue-admin Read scope",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-scope:create",
			Description: "blue-admin Create scope",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-scope:update",
			Description: "blue-admin Update scope",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-scope:delete",
			Description: "blue-admin Delete scope",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-resource:read",
			Description: "blue-admin Read resource",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-resource:create",
			Description: "blue-admin Create resource",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-resource:update",
			Description: "blue-admin Update resource",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-resource:delete",
			Description: "blue-admin Delete resource",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-jwtsalt:read",
			Description: "blue-admin Read jwtsalt",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-jwtsalt:create",
			Description: "blue-admin Create jwtsalt",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-jwtsalt:update",
			Description: "blue-admin Update jwtsalt",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-admin-jwtsalt:delete",
			Description: "blue-admin Delete jwtsalt",
			Active:      BoolPtr(true),
		},
	}

	resources := []Resource{
		{
			Name:        "blue_admin_can_view_group",
			Description: "Allows viewing of group",
			Method:      "GET",
			RoutePath:   "/blue_admin/group",
		},
		{
			Name:        "blue_admin_can_view_group_single",
			Description: "Allows viewing of group (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/group/:group_id",
		},
		{
			Name:        "blue_admin_can_add_group",
			Description: "Allows creating of group",
			Method:      "POST",
			RoutePath:   "/blue_admin/group",
		},
		{
			Name:        "blue_admin_can_change_group",
			Description: "Allows Updating of group",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/group/:group_id",
		},
		{
			Name:        "blue_admin_can_delete_group",
			Description: "Allows Deleting of group",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/group/:group_id",
		},

		{
			Name:        "blue_admin_can_view_user_relation_group",
			Description: "Allows Getting of users of group",
			Method:      "GET",
			RoutePath:   "/blue_admin/usergroup/:group_id",
		},
		{
			Name:        "blue_admin_can_view_users_complement_group",
			Description: "Allows Getting of all users not attached to group",
			Method:      "GET",
			RoutePath:   "/blue_admin/usercomplementgroup/:group_id",
		},
		{
			Name:        "blue_admin_can_view_users_attached_group",
			Description: "Allows Getting of all users of group",
			Method:      "GET",
			RoutePath:   "/blue_admin/usernoncomplementgroup/:group_id",
		},
		{
			Name:        "blue_admin_can_add_users_attached_group",
			Description: "Allows Adding users to group",
			Method:      "POST",
			RoutePath:   "/usergroup/:user_id/:group_id",
		},
		{
			Name:        "blue_admin_can_delete_users_attached_group",
			Description: "Allows Removing of user from group",
			Method:      "DELETE",
			RoutePath:   "/usergroup/:user_id/:group_id",
		},

		{
			Name:        "blue_admin_can_view_scope_relation_group",
			Description: "Allows Getting of scopes of group",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopegroup/:group_id",
		},
		{
			Name:        "blue_admin_can_view_scopes_complement_group",
			Description: "Allows Getting of all scopes not attached to group",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopecomplementgroup/:group_id",
		},
		{
			Name:        "blue_admin_can_view_scopes_attached_group",
			Description: "Allows Getting of all scopes of group",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopenoncomplementgroup/:group_id",
		},
		{
			Name:        "blue_admin_can_add_scopes_attached_group",
			Description: "Allows Adding scopes to group",
			Method:      "POST",
			RoutePath:   "/scopegroup/:scope_id/:group_id",
		},
		{
			Name:        "blue_admin_can_delete_scopes_attached_group",
			Description: "Allows Removing of scope from group",
			Method:      "DELETE",
			RoutePath:   "/scopegroup/:scope_id/:group_id",
		},

		{
			Name:        "blue_admin_can_view_app",
			Description: "Allows viewing of app",
			Method:      "GET",
			RoutePath:   "/blue_admin/app",
		},
		{
			Name:        "blue_admin_can_view_app_single",
			Description: "Allows viewing of app (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/app/:app_id",
		},
		{
			Name:        "blue_admin_can_add_app",
			Description: "Allows creating of app",
			Method:      "POST",
			RoutePath:   "/blue_admin/app",
		},
		{
			Name:        "blue_admin_can_change_app",
			Description: "Allows Updating of app",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/app/:app_id",
		},
		{
			Name:        "blue_admin_can_delete_app",
			Description: "Allows Deleting of app",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/app/:app_id",
		},

		{
			Name:        "blue_admin_can_view_group_relation_app",
			Description: "Allows Getting of groups of app",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupapp/:app_id",
		},
		{
			Name:        "blue_admin_can_view_groups_complement_app",
			Description: "Allows Getting of all groups not attached to app",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupcomplementapp/:app_id",
		},
		{
			Name:        "blue_admin_can_view_groups_attached_app",
			Description: "Allows Getting of all groups of app",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupnoncomplementapp/:app_id",
		},
		{
			Name:        "blue_admin_can_add_groups_attached_app",
			Description: "Allows Adding groups to app",
			Method:      "POST",
			RoutePath:   "/groupapp/:group_id/:app_id",
		},
		{
			Name:        "blue_admin_can_delete_groups_attached_app",
			Description: "Allows Removing of group from app",
			Method:      "DELETE",
			RoutePath:   "/groupapp/:group_id/:app_id",
		},

		{
			Name:        "blue_admin_can_view_user",
			Description: "Allows viewing of user",
			Method:      "GET",
			RoutePath:   "/blue_admin/user",
		},
		{
			Name:        "blue_admin_can_view_user_single",
			Description: "Allows viewing of user (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/user/:user_id",
		},
		{
			Name:        "blue_admin_can_add_user",
			Description: "Allows creating of user",
			Method:      "POST",
			RoutePath:   "/blue_admin/user",
		},
		{
			Name:        "blue_admin_can_change_user",
			Description: "Allows Updating of user",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/user/:user_id",
		},
		{
			Name:        "blue_admin_can_delete_user",
			Description: "Allows Deleting of user",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/user/:user_id",
		},

		{
			Name:        "blue_admin_can_view_group_relation_user",
			Description: "Allows Getting of groups of user",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupuser/:user_id",
		},
		{
			Name:        "blue_admin_can_view_groups_complement_user",
			Description: "Allows Getting of all groups not attached to user",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupcomplementuser/:user_id",
		},
		{
			Name:        "blue_admin_can_view_groups_attached_user",
			Description: "Allows Getting of all groups of user",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupnoncomplementuser/:user_id",
		},
		{
			Name:        "blue_admin_can_add_groups_attached_user",
			Description: "Allows Adding groups to user",
			Method:      "POST",
			RoutePath:   "/groupuser/:group_id/:user_id",
		},
		{
			Name:        "blue_admin_can_delete_groups_attached_user",
			Description: "Allows Removing of group from user",
			Method:      "DELETE",
			RoutePath:   "/groupuser/:group_id/:user_id",
		},

		{
			Name:        "blue_admin_can_view_scope_relation_user",
			Description: "Allows Getting of scopes of user",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopeuser/:user_id",
		},
		{
			Name:        "blue_admin_can_view_scopes_complement_user",
			Description: "Allows Getting of all scopes not attached to user",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopecomplementuser/:user_id",
		},
		{
			Name:        "blue_admin_can_view_scopes_attached_user",
			Description: "Allows Getting of all scopes of user",
			Method:      "GET",
			RoutePath:   "/blue_admin/scopenoncomplementuser/:user_id",
		},
		{
			Name:        "blue_admin_can_add_scopes_attached_user",
			Description: "Allows Adding scopes to user",
			Method:      "POST",
			RoutePath:   "/scopeuser/:scope_id/:user_id",
		},
		{
			Name:        "blue_admin_can_delete_scopes_attached_user",
			Description: "Allows Removing of scope from user",
			Method:      "DELETE",
			RoutePath:   "/scopeuser/:scope_id/:user_id",
		},

		{
			Name:        "blue_admin_can_view_scope",
			Description: "Allows viewing of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/scope",
		},
		{
			Name:        "blue_admin_can_view_scope_single",
			Description: "Allows viewing of scope (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/scope/:scope_id",
		},
		{
			Name:        "blue_admin_can_add_scope",
			Description: "Allows creating of scope",
			Method:      "POST",
			RoutePath:   "/blue_admin/scope",
		},
		{
			Name:        "blue_admin_can_change_scope",
			Description: "Allows Updating of scope",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/scope/:scope_id",
		},
		{
			Name:        "blue_admin_can_delete_scope",
			Description: "Allows Deleting of scope",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/scope/:scope_id",
		},

		{
			Name:        "blue_admin_can_view_resource_relation_scope",
			Description: "Allows Getting of resources of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/resourcescope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_resources_complement_scope",
			Description: "Allows Getting of all resources not attached to scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/resourcecomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_resources_attached_scope",
			Description: "Allows Getting of all resources of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/resourcenoncomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_add_resources_attached_scope",
			Description: "Allows Adding resources to scope",
			Method:      "POST",
			RoutePath:   "/resourcescope/:resource_id/:scope_id",
		},
		{
			Name:        "blue_admin_can_delete_resources_attached_scope",
			Description: "Allows Removing of resource from scope",
			Method:      "DELETE",
			RoutePath:   "/resourcescope/:resource_id/:scope_id",
		},

		{
			Name:        "blue_admin_can_view_group_relation_scope",
			Description: "Allows Getting of groups of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_groups_complement_scope",
			Description: "Allows Getting of all groups not attached to scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupcomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_groups_attached_scope",
			Description: "Allows Getting of all groups of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/groupnoncomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_add_groups_attached_scope",
			Description: "Allows Adding groups to scope",
			Method:      "POST",
			RoutePath:   "/groupscope/:group_id/:scope_id",
		},
		{
			Name:        "blue_admin_can_delete_groups_attached_scope",
			Description: "Allows Removing of group from scope",
			Method:      "DELETE",
			RoutePath:   "/groupscope/:group_id/:scope_id",
		},

		{
			Name:        "blue_admin_can_view_user_relation_scope",
			Description: "Allows Getting of users of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/userscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_users_complement_scope",
			Description: "Allows Getting of all users not attached to scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/usercomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_view_users_attached_scope",
			Description: "Allows Getting of all users of scope",
			Method:      "GET",
			RoutePath:   "/blue_admin/usernoncomplementscope/:scope_id",
		},
		{
			Name:        "blue_admin_can_add_users_attached_scope",
			Description: "Allows Adding users to scope",
			Method:      "POST",
			RoutePath:   "/userscope/:user_id/:scope_id",
		},
		{
			Name:        "blue_admin_can_delete_users_attached_scope",
			Description: "Allows Removing of user from scope",
			Method:      "DELETE",
			RoutePath:   "/userscope/:user_id/:scope_id",
		},

		{
			Name:        "blue_admin_can_view_resource",
			Description: "Allows viewing of resource",
			Method:      "GET",
			RoutePath:   "/blue_admin/resource",
		},
		{
			Name:        "blue_admin_can_view_resource_single",
			Description: "Allows viewing of resource (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/resource/:resource_id",
		},
		{
			Name:        "blue_admin_can_add_resource",
			Description: "Allows creating of resource",
			Method:      "POST",
			RoutePath:   "/blue_admin/resource",
		},
		{
			Name:        "blue_admin_can_change_resource",
			Description: "Allows Updating of resource",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/resource/:resource_id",
		},
		{
			Name:        "blue_admin_can_delete_resource",
			Description: "Allows Deleting of resource",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/resource/:resource_id",
		},

		{
			Name:        "blue_admin_can_view_jwtsalt",
			Description: "Allows viewing of jwtsalt",
			Method:      "GET",
			RoutePath:   "/blue_admin/jwtsalt",
		},
		{
			Name:        "blue_admin_can_view_jwtsalt_single",
			Description: "Allows viewing of jwtsalt (single)",
			Method:      "GET",
			RoutePath:   "/blue_admin/jwtsalt/:jwtsalt_id",
		},
		{
			Name:        "blue_admin_can_add_jwtsalt",
			Description: "Allows creating of jwtsalt",
			Method:      "POST",
			RoutePath:   "/blue_admin/jwtsalt",
		},
		{
			Name:        "blue_admin_can_change_jwtsalt",
			Description: "Allows Updating of jwtsalt",
			Method:      "PATCH",
			RoutePath:   "/blue_admin/jwtsalt/:jwtsalt_id",
		},
		{
			Name:        "blue_admin_can_delete_jwtsalt",
			Description: "Allows Deleting of jwtsalt",
			Method:      "DELETE",
			RoutePath:   "/blue_admin/jwtsalt/:jwtsalt_id",
		},
	}

	// ########################
	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&apps).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&groups).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&scopes).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&resources).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	// commit transaction
	db.Commit()

	log.Println("Successfully created apps, groups and scopes")
}
