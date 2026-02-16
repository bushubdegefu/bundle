package blue_admin

//	@title			Swagger blue-admin API
//	@version		0.1
//	@description	This is blue-admin API OPENAPI Documentation.
//	@termsOfService	http://swagger.io/terms/
//  @BasePath  /api/v1

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						X-APP-TOKEN
//	@description				Description for what is this security definition being used

//	@securityDefinitions.apikey Refresh
//	@in							header
//	@name						X-REFRESH-TOKEN
//	@description				Description for what is this security definition being used

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/controllers"
	"github.com/gofiber/fiber/v3"
)

// Please Note the sequence you mount the middlewares
func SetupRoutes(app *fiber.App, ctrls *controllers.BlueAdminController) {

	// then authentication middlware
	gapp := app.Group("/api/v1/blue_admin")

	gapp.Post("/login", ctrls.Login).Name("login")
	gapp.Get("/user/details", ctrls.GetUserDetails).Name("user_details")
	gapp.Get("/group", ctrls.GetGroups).Name("blue_admin_can_view_group")
	gapp.Get("/group/:group_id", ctrls.GetGroupByID).Name("blue_admin_can_view_group")
	gapp.Post("/group", ctrls.PostGroup).Name("blue_admin_can_add_group")
	gapp.Patch("/group/:group_id", ctrls.PatchGroup).Name("blue_admin_can_change_group")
	gapp.Delete("/group/:group_id", ctrls.DeleteGroup).Name("blue_admin_can_delete_group")

	gapp.Post("/groupuser/:user_id/:group_id", ctrls.AddUserToGroup).Name("blue_admin_can_add_user")
	gapp.Delete("/groupuser/:user_id/:group_id", ctrls.DeleteUserFromGroup).Name("blue_admin_can_delete_user")
	gapp.Get("/groupuser/:group_id", ctrls.GetUsersOfGroups).Name("blue_admin_can_view_user")
	gapp.Get("/usernoncomplementgroup/:group_id", ctrls.GetAllUsersOfGroups).Name("blue_admin_can_view_usercomplement")
	gapp.Get("/usercomplementgroup/:group_id", ctrls.GetUserComplementGroups).Name("blue_admin_can_view_usercomplement")

	gapp.Post("/groupscope/:scope_id/:group_id", ctrls.AddScopeToGroup).Name("blue_admin_can_add_scope")
	gapp.Delete("/groupscope/:scope_id/:group_id", ctrls.DeleteScopeFromGroup).Name("blue_admin_can_delete_scope")
	gapp.Get("/groupscope/:group_id", ctrls.GetScopesOfGroups).Name("blue_admin_can_view_scope")
	gapp.Get("/scopenoncomplementgroup/:group_id", ctrls.GetAllScopesOfGroups).Name("blue_admin_can_view_scopecomplement")
	gapp.Get("/scopecomplementgroup/:group_id", ctrls.GetScopeComplementGroups).Name("blue_admin_can_view_scopecomplement")

	gapp.Get("/app", ctrls.GetApps).Name("blue_admin_can_view_app")
	gapp.Get("/app/:app_id", ctrls.GetAppByID).Name("blue_admin_can_view_app")
	gapp.Post("/app", ctrls.PostApp).Name("blue_admin_can_add_app")
	gapp.Patch("/app/:app_id", ctrls.PatchApp).Name("blue_admin_can_change_app")
	gapp.Delete("/app/:app_id", ctrls.DeleteApp).Name("blue_admin_can_delete_app")

	gapp.Post("/appgroup/:group_id/:app_id", ctrls.AddGroupToApp).Name("blue_admin_can_add_group")
	gapp.Delete("/appgroup/:group_id/:app_id", ctrls.DeleteGroupFromApp).Name("blue_admin_can_delete_group")
	gapp.Get("/appgroup/:app_id", ctrls.GetGroupsOfApps).Name("blue_admin_can_view_group")
	gapp.Get("/groupnoncomplementapp/:app_id", ctrls.GetAllGroupsOfApps).Name("blue_admin_can_view_groupcomplement")
	gapp.Get("/groupcomplementapp/:app_id", ctrls.GetGroupComplementApps).Name("blue_admin_can_view_groupcomplement")

	gapp.Get("/user", ctrls.GetUsers).Name("blue_admin_can_view_user")
	gapp.Get("/user/:user_id", ctrls.GetUserByID).Name("blue_admin_can_view_user")
	gapp.Post("/user", ctrls.PostUser).Name("blue_admin_can_add_user")
	gapp.Patch("/user/:user_id", ctrls.PatchUser).Name("blue_admin_can_change_user")
	gapp.Delete("/user/:user_id", ctrls.DeleteUser).Name("blue_admin_can_delete_user")

	gapp.Post("/usergroup/:group_id/:user_id", ctrls.AddGroupToUser).Name("blue_admin_can_add_group")
	gapp.Delete("/usergroup/:group_id/:user_id", ctrls.DeleteGroupFromUser).Name("blue_admin_can_delete_group")
	gapp.Get("/usergroup/:user_id", ctrls.GetGroupsOfUsers).Name("blue_admin_can_view_group")
	gapp.Get("/groupnoncomplementuser/:user_id", ctrls.GetAllGroupsOfUsers).Name("blue_admin_can_view_groupcomplement")
	gapp.Get("/groupcomplementuser/:user_id", ctrls.GetGroupComplementUsers).Name("blue_admin_can_view_groupcomplement")

	gapp.Post("/userscope/:scope_id/:user_id", ctrls.AddScopeToUser).Name("blue_admin_can_add_scope")
	gapp.Delete("/userscope/:scope_id/:user_id", ctrls.DeleteScopeFromUser).Name("blue_admin_can_delete_scope")
	gapp.Get("/userscope/:user_id", ctrls.GetScopesOfUsers).Name("blue_admin_can_view_scope")
	gapp.Get("/scopenoncomplementuser/:user_id", ctrls.GetAllScopesOfUsers).Name("blue_admin_can_view_scopecomplement")
	gapp.Get("/scopecomplementuser/:user_id", ctrls.GetScopeComplementUsers).Name("blue_admin_can_view_scopecomplement")

	gapp.Get("/scope", ctrls.GetScopes).Name("blue_admin_can_view_scope")
	gapp.Get("/scope/:scope_id", ctrls.GetScopeByID).Name("blue_admin_can_view_scope")
	gapp.Post("/scope", ctrls.PostScope).Name("blue_admin_can_add_scope")
	gapp.Patch("/scope/:scope_id", ctrls.PatchScope).Name("blue_admin_can_change_scope")
	gapp.Delete("/scope/:scope_id", ctrls.DeleteScope).Name("blue_admin_can_delete_scope")

	gapp.Post("/scoperesource/:resource_id/:scope_id", ctrls.AddResourceToScope).Name("blue_admin_can_add_resource")
	gapp.Delete("/scoperesource/:resource_id/:scope_id", ctrls.DeleteResourceFromScope).Name("blue_admin_can_delete_resource")
	gapp.Get("/scoperesource/:scope_id", ctrls.GetResourcesOfScopes).Name("blue_admin_can_view_resource")
	gapp.Get("/resourcenoncomplementscope/:scope_id", ctrls.GetAllResourcesOfScopes).Name("blue_admin_can_view_resourcecomplement")
	gapp.Get("/resourcecomplementscope/:scope_id", ctrls.GetResourceComplementScopes).Name("blue_admin_can_view_resourcecomplement")

	gapp.Post("/scopegroup/:group_id/:scope_id", ctrls.AddGroupToScope).Name("blue_admin_can_add_group")
	gapp.Delete("/scopegroup/:group_id/:scope_id", ctrls.DeleteGroupFromScope).Name("blue_admin_can_delete_group")
	gapp.Get("/scopegroup/:scope_id", ctrls.GetGroupsOfScopes).Name("blue_admin_can_view_group")
	gapp.Get("/groupnoncomplementscope/:scope_id", ctrls.GetAllGroupsOfScopes).Name("blue_admin_can_view_groupcomplement")
	gapp.Get("/groupcomplementscope/:scope_id", ctrls.GetGroupComplementScopes).Name("blue_admin_can_view_groupcomplement")

	gapp.Post("/scopeuser/:user_id/:scope_id", ctrls.AddUserToScope).Name("blue_admin_can_add_user")
	gapp.Delete("/scopeuser/:user_id/:scope_id", ctrls.DeleteUserFromScope).Name("blue_admin_can_delete_user")
	gapp.Get("/scopeuser/:scope_id", ctrls.GetUsersOfScopes).Name("blue_admin_can_view_user")
	gapp.Get("/usernoncomplementscope/:scope_id", ctrls.GetAllUsersOfScopes).Name("blue_admin_can_view_usercomplement")
	gapp.Get("/usercomplementscope/:scope_id", ctrls.GetUserComplementScopes).Name("blue_admin_can_view_usercomplement")

	gapp.Get("/resource", ctrls.GetResources).Name("blue_admin_can_view_resource")
	gapp.Get("/resource/:resource_id", ctrls.GetResourceByID).Name("blue_admin_can_view_resource")
	gapp.Post("/resource", ctrls.PostResource).Name("blue_admin_can_add_resource")
	gapp.Patch("/resource/:resource_id", ctrls.PatchResource).Name("blue_admin_can_change_resource")
	gapp.Delete("/resource/:resource_id", ctrls.DeleteResource).Name("blue_admin_can_delete_resource")

	gapp.Get("/jwtsalt", ctrls.GetJwtSalts).Name("blue_admin_can_view_jwtsalt")
	gapp.Get("/jwtsalt/:jwtsalt_id", ctrls.GetJwtSaltByID).Name("blue_admin_can_view_jwtsalt")
	gapp.Post("/jwtsalt", ctrls.PostJwtSalt).Name("blue_admin_can_add_jwtsalt")
	gapp.Patch("/jwtsalt/:jwtsalt_id", ctrls.PatchJwtSalt).Name("blue_admin_can_change_jwtsalt")
	gapp.Delete("/jwtsalt/:jwtsalt_id", ctrls.DeleteJwtSalt).Name("blue_admin_can_delete_jwtsalt")

}
