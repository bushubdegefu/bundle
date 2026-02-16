package controllers

import (

	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	scopeSearchFields = []string{"name", "description", "active"}
)

// GetScopes function to get a Scopes with pagination and searchFields
// @Summary Get Scopes
// @Description Get Scopes
// @Tags Scopes
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param description query string false "Search by description optional field string"
// @Param active query string false "Search by active optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.ScopeGet]{data=[]models.ScopeGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scope [get]
func (ctrl *BlueAdminController) GetScopes(contx fiber.Ctx) error {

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

	// initalize resp
	resp_err := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp_err)

	//  checking if query parameters  are correct
	if Page == 0 || Limit == 0 {
		resp_err.Message = "Not allowed Params"
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// Getting search fields
	searchTerm := common.GetSearchMap()
	defer common.PutSearchMap(searchTerm)

	for _, field := range scopeSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, scopeSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ScopesPool.Get()
	defer models.ScopesPool.Put(itemsPtr)

	// Fetch scopes from service
	totalCount, err := ctrl.Svc.GetScopes(contx.Context(), pagination, searchTerm, itemsPtr)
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
	resp.Items = *itemsPtr
	resp.Total = totalCount
	resp.Page = uint(Page)
	resp.Size = uint(Limit)

	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// GetScopeByID is a function to get a Scopes by ID
// @Summary Get Scope by ID
// @Description Get scope by ID
// @Tags Scopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[models.ScopeGet]{data=models.ScopeGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scope/{scope_id} [get]
func (ctrl *BlueAdminController) GetScopeByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Scope

	// Fetch scope from service
	err := ctrl.Svc.GetOneScope(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ScopeGetItemPool.Get()
	defer models.ScopeGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Scope to data
// @Summary Add a new Scope
// @Description Add Scope
// @Tags Scopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope body models.ScopePost true "Add Scope"
// @Success 200 {object} common.ResponseHTTP[models.ScopePost]{data=models.ScopePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scope [post]
func (ctrl *BlueAdminController) PostScope(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_scope := models.ScopePostItemPool.Get()
	defer models.ScopePostItemPool.Put(posted_scope)
	posted_scope.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_scope); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_scope); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ScopePool.Get()
	defer models.ScopePool.Put(poolItem)

	// post scope from service
	err := ctrl.Svc.CreateScope(contx.Context(), posted_scope, poolItem)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Patch Scope to data
// @Summary Patch Scope
// @Description Patch Scope
// @Tags Scopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope body models.ScopePatch true "Patch Scope"
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[models.ScopeGet]{data=models.ScopePatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scope/{scope_id} [patch]
func (ctrl *BlueAdminController) PatchScope(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_scope := models.ScopePatchItemPool.Get()
	defer models.ScopePatchItemPool.Put(patch_scope)
	patch_scope.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("scope_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_scope); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_scope); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ScopePool.Get()
	defer models.ScopePool.Put(poolItem)

	// patch scope from service
	err := ctrl.Svc.UpdateScope(contx.Context(), patch_scope, id, poolItem)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// DeleteScopes function removes a scope by ID
// @Summary Remove Scope by ID
// @Description Remove scope by ID
// @Tags Scopes
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param scope_id path string true "Scope ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/scope/{scope_id} [delete]
func (ctrl *BlueAdminController) DeleteScope(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("scope_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete scope from service
	err := ctrl.Svc.DeleteScope(contx.Context(), id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}
