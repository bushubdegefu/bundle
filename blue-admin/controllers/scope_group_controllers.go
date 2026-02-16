package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Group
// ##########################################################
// Add Group to Scope
// @Summary Add Scope to Group
// @Description Add Group Scope
// @Tags ScopeGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopegroup/{group_id}/{scope_id} [post]
func (ctrl *BlueAdminController) AddGroupToScope(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddScopeToGroup(contx.Context(), scope_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Group to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Group from Scope
// @Summary Delete Group
// @Description Delete Group Scope
// @Tags ScopeGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.ScopePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopegroup/{group_id}/{scope_id} [delete]
func (ctrl *BlueAdminController) DeleteGroupFromScope(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing GroupFromScope
	err := ctrl.Svc.RemoveScopeFromGroup(contx.Context(), scope_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Group to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Groups of Scope
// @Summary Get Scope to Group
// @Description Get Group Scope
// @Tags ScopeGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.GroupGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scopegroup/{scope_id} [get]
func (ctrl *BlueAdminController) GetGroupsOfScopes(contx fiber.Ctx) error {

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
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetScopeGroups(contx.Context(), scope_id, pagination, itemsPtr)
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

// Get Groups of Scope Not Complement
// @Summary Get Scope to Group Complement
// @Description Get Group Scope Complement
// @Tags ScopeGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupnoncomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetAllGroupsOfScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch scopes relations from service
	err := ctrl.Svc.GetAllGroupsForScope(contx.Context(), scope_id, itemsPtr)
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

// Get Groups of Scope Complement
// @Summary Get Scope to Group Not Complement
// @Description Get Group Scope Not Complement
// @Tags ScopeGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupcomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetGroupComplementScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch scopes from service
	err := ctrl.Svc.GetAllGroupsscopeDoesNotHave(contx.Context(), scope_id, itemsPtr)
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
