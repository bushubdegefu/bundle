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
// Add Scope to Group
// @Summary Add Group to Scope
// @Description Add Scope Group
// @Tags GroupScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupscope/{scope_id}/{group_id} [post]
func (ctrl *BlueAdminController) AddScopeToGroup(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddGroupToScope(contx.Context(), group_id, scope_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Scope to  Group."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Scope from Group
// @Summary Delete Scope
// @Description Delete Scope Group
// @Tags GroupScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Param group_id path string true "Group ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.GroupPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupscope/{scope_id}/{group_id} [delete]
func (ctrl *BlueAdminController) DeleteScopeFromGroup(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing ScopeFromGroup
	err := ctrl.Svc.RemoveGroupFromScope(contx.Context(), group_id, scope_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Scope to  Group."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Scopes of Group
// @Summary Get Group to Scope
// @Description Get Scope Group
// @Tags GroupScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.ScopeGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupscope/{group_id} [get]
func (ctrl *BlueAdminController) GetScopesOfGroups(contx fiber.Ctx) error {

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
	group_id := contx.Params("group_id")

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
	totalCount, err := ctrl.Svc.GetGroupScopes(contx.Context(), group_id, pagination, itemsPtr)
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

// Get Scopes of Group Not Complement
// @Summary Get Group to Scope Complement
// @Description Get Scope Group Complement
// @Tags GroupScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ScopeGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopenoncomplementgroup/{group_id} [get]
func (ctrl *BlueAdminController) GetAllScopesOfGroups(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// Fetch groups relations from service
	err := ctrl.Svc.GetAllScopesForGroup(contx.Context(), group_id, itemsPtr)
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

// Get Scopes of Group Complement
// @Summary Get Group to Scope Not Complement
// @Description Get Scope Group Not Complement
// @Tags GroupScopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ScopeGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopecomplementgroup/{group_id} [get]
func (ctrl *BlueAdminController) GetScopeComplementGroups(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// Fetch groups from service
	err := ctrl.Svc.GetAllScopesgroupDoesNotHave(contx.Context(), group_id, itemsPtr)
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
