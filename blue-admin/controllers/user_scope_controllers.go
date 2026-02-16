package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Scope
// ##########################################################
// Add Scope to User
// @Summary Add User to Scope
// @Description Add Scope User
// @Tags UserScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/userscope/{scope_id}/{user_id} [post]
func (ctrl *BlueAdminController) AddScopeToUser(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddUserToScope(contx.Context(), user_id, scope_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Scope to  User."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Scope from User
// @Summary Delete Scope
// @Description Delete Scope User
// @Tags UserScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Param user_id path string true "User ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.UserPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/userscope/{scope_id}/{user_id} [delete]
func (ctrl *BlueAdminController) DeleteScopeFromUser(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing ScopeFromUser
	err := ctrl.Svc.RemoveUserFromScope(contx.Context(), user_id, scope_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Scope to  User."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Scopes of User
// @Summary Get User to Scope
// @Description Get Scope User
// @Tags UserScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.ScopeGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/userscope/{user_id} [get]
func (ctrl *BlueAdminController) GetScopesOfUsers(contx fiber.Ctx) error {

	// initalize resp
	resp_err := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp_err)

	// Access the low-level fasthttp args
	args := contx.Request().URI().QueryArgs()

	//  parsing Query Prameters
	Page := 1
	if v, err := args.GetUint("page"); err == nil {
		Page = int(v)
	}

	Limit := 10
	if v, err := args.GetUint("size"); err == nil {
		Limit = int(v)
	}

	//  checking if query parameters  are correct
	if Page == 0 || Limit == 0 {
		resp_err.Message = "Not Allowed Params"
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// validate path params
	user_id := contx.Params("user_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetUserScopes(contx.Context(), user_id, pagination, itemsPtr)
	if err != nil {
		resp_err.Message = err.Error()
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// Send paginated response
	resp := common.GetResponsePagination()
	defer common.PutResponsePagination(resp)
	resp.Success = true
	resp.Message = "Success."
	resp.Items = itemsPtr
	resp.Total = totalCount
	resp.Page = uint(Page)
	resp.Size = uint(Limit)

	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// #########################
// No Pagination Services###
// #########################

// Get Scopes of User Not Complement
// @Summary Get User to Scope Complement
// @Description Get Scope User Complement
// @Tags UserScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ScopeGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopenoncomplementuser/{user_id} [get]
func (ctrl *BlueAdminController) GetAllScopesOfUsers(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// Fetch users relations from service
	err := ctrl.Svc.GetAllScopesForUser(contx.Context(), user_id, itemsPtr)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// return value if transaction is sucessfull
	resp.Success = true
	resp.Message = "Success"
	resp.Data = itemsPtr
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Scopes of User Complement
// @Summary Get User to Scope Not Complement
// @Description Get Scope User Not Complement
// @Tags UserScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ScopeGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopecomplementuser/{user_id} [get]
func (ctrl *BlueAdminController) GetScopeComplementUsers(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// Fetch users from service
	err := ctrl.Svc.GetAllScopesuserDoesNotHave(contx.Context(), user_id, itemsPtr)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// return value if transaction is sucessfull
	resp.Success = true
	resp.Message = "Success"
	resp.Data = itemsPtr
	return common.SendJSON(contx, fiber.StatusOK, resp)
}
