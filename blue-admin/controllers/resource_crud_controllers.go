package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	resourceSearchFields = []string{"name", "description", "method"}
)

// GetResources function to get a Resources with pagination and searchFields
// @Summary Get Resources
// @Description Get Resources
// @Tags Resources
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param description query string false "Search by description optional field string"
// @Param method query string false "Search by method optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.ResourceGet]{data=[]models.ResourceGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resource [get]
func (ctrl *BlueAdminController) GetResources(contx fiber.Ctx) error {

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

	for _, field := range resourceSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, resourceSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ResourcesPool.Get()
	defer models.ResourcesPool.Put(itemsPtr)

	// Fetch resources from service
	totalCount, err := ctrl.Svc.GetResources(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetResourceByID is a function to get a Resources by ID
// @Summary Get Resource by ID
// @Description Get resource by ID
// @Tags Resources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource_id path string true "Resource ID"
// @Success 200 {object} common.ResponseHTTP[models.ResourceGet]{data=models.ResourceGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resource/{resource_id} [get]
func (ctrl *BlueAdminController) GetResourceByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("resource_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Resource

	// Fetch resource from service
	err := ctrl.Svc.GetOneResource(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ResourceGetItemPool.Get()
	defer models.ResourceGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Resource to data
// @Summary Add a new Resource
// @Description Add Resource
// @Tags Resources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource body models.ResourcePost true "Add Resource"
// @Success 200 {object} common.ResponseHTTP[models.ResourcePost]{data=models.ResourcePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resource [post]
func (ctrl *BlueAdminController) PostResource(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_resource := models.ResourcePostItemPool.Get()
	defer models.ResourcePostItemPool.Put(posted_resource)
	posted_resource.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_resource); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_resource); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ResourcePool.Get()
	defer models.ResourcePool.Put(poolItem)

	// post resource from service
	err := ctrl.Svc.CreateResource(contx.Context(), posted_resource, poolItem)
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

// Patch Resource to data
// @Summary Patch Resource
// @Description Patch Resource
// @Tags Resources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource body models.ResourcePatch true "Patch Resource"
// @Param resource_id path string true "Resource ID"
// @Success 200 {object} common.ResponseHTTP[models.ResourceGet]{data=models.ResourcePatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resource/{resource_id} [patch]
func (ctrl *BlueAdminController) PatchResource(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_resource := models.ResourcePatchItemPool.Get()
	defer models.ResourcePatchItemPool.Put(patch_resource)
	patch_resource.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("resource_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_resource); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_resource); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ResourcePool.Get()
	defer models.ResourcePool.Put(poolItem)

	// patch resource from service
	err := ctrl.Svc.UpdateResource(contx.Context(), patch_resource, id, poolItem)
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

// DeleteResources function removes a resource by ID
// @Summary Remove Resource by ID
// @Description Remove resource by ID
// @Tags Resources
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param resource_id path string true "Resource ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/resource/{resource_id} [delete]
func (ctrl *BlueAdminController) DeleteResource(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("resource_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete resource from service
	err := ctrl.Svc.DeleteResource(contx.Context(), id)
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
