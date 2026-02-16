package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to User
// ##########################################################
// Add User to Scope
// @Summary Add Scope to User
// @Description Add User Scope
// @Tags ScopeUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopeuser/{user_id}/{scope_id} [post]
func (ctrl *BlueAdminController) AddUserToScope(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddScopeToUser(contx.Context(), scope_id, user_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added User to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete User from Scope
// @Summary Delete User
// @Description Delete User Scope
// @Tags ScopeUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.ScopePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopeuser/{user_id}/{scope_id} [delete]
func (ctrl *BlueAdminController) DeleteUserFromScope(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing UserFromScope
	err := ctrl.Svc.RemoveScopeFromUser(contx.Context(), scope_id, user_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing User to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Users of Scope
// @Summary Get Scope to User
// @Description Get User Scope
// @Tags ScopeUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.UserGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopeuser/{scope_id} [get]
func (ctrl *BlueAdminController) GetUsersOfScopes(contx fiber.Ctx) error {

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
	scope_id := contx.Params("scope_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetScopeUsers(contx.Context(), scope_id, pagination, itemsPtr)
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

// Get Users of Scope Not Complement
// @Summary Get Scope to User Complement
// @Description Get User Scope Complement
// @Tags ScopeUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.UserGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usernoncomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetAllUsersOfScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// Fetch scopes relations from service
	err := ctrl.Svc.GetAllUsersForScope(contx.Context(), scope_id, itemsPtr)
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

// Get Users of Scope Complement
// @Summary Get Scope to User Not Complement
// @Description Get User Scope Not Complement
// @Tags ScopeUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.UserGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usercomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetUserComplementScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// Fetch scopes from service
	err := ctrl.Svc.GetAllUsersscopeDoesNotHave(contx.Context(), scope_id, itemsPtr)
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
