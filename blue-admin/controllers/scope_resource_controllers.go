package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Resource
// ##########################################################
// Add Resource to Scope
// @Summary Add Scope to Resource
// @Description Add Resource Scope
// @Tags ScopeResources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource_id path string true "Resource ID"
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scoperesource/{resource_id}/{scope_id} [post]
func (ctrl *BlueAdminController) AddResourceToScope(contx fiber.Ctx) error {

	// validate path params
	resource_id := contx.Params("resource_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddScopeToResource(contx.Context(), scope_id, resource_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Resource to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Resource from Scope
// @Summary Delete Resource
// @Description Delete Resource Scope
// @Tags ScopeResources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource_id path string true "Resource ID"
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.ScopePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scoperesource/{resource_id}/{scope_id} [delete]
func (ctrl *BlueAdminController) DeleteResourceFromScope(contx fiber.Ctx) error {

	// validate path params
	resource_id := contx.Params("resource_id")

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing ResourceFromScope
	err := ctrl.Svc.RemoveScopeFromResource(contx.Context(), scope_id, resource_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Resource to  Scope."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Resources of Scope
// @Summary Get Scope to Resource
// @Description Get Resource Scope
// @Tags ScopeResources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.ResourceGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scoperesource/{scope_id} [get]
func (ctrl *BlueAdminController) GetResourcesOfScopes(contx fiber.Ctx) error {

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
	itemsPtr := models.ResourcesPool.Get()
	defer models.ResourcesPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetScopeResources(contx.Context(), scope_id, pagination, itemsPtr)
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

// Get Resources of Scope Not Complement
// @Summary Get Scope to Resource Complement
// @Description Get Resource Scope Complement
// @Tags ScopeResources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ResourceGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resourcenoncomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetAllResourcesOfScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ResourcesPool.Get()
	defer models.ResourcesPool.Put(itemsPtr)

	// Fetch scopes relations from service
	err := ctrl.Svc.GetAllResourcesForScope(contx.Context(), scope_id, itemsPtr)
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

// Get Resources of Scope Complement
// @Summary Get Scope to Resource Not Complement
// @Description Get Resource Scope Not Complement
// @Tags ScopeResources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ResourceGet}
// @Param scope_id path string true "Scope ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resourcecomplementscope/{scope_id} [get]
func (ctrl *BlueAdminController) GetResourceComplementScopes(contx fiber.Ctx) error {

	// validate path params
	scope_id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ResourcesPool.Get()
	defer models.ResourcesPool.Put(itemsPtr)

	// Fetch scopes from service
	err := ctrl.Svc.GetAllResourcesscopeDoesNotHave(contx.Context(), scope_id, itemsPtr)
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
