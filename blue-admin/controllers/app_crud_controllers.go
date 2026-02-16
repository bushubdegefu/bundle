package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	appSearchFields = []string{"name", "description", "active"}
)

// GetApps function to get a Apps with pagination and searchFields
// @Summary Get Apps
// @Description Get Apps
// @Tags Apps
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param description query string false "Search by description optional field string"
// @Param active query string false "Search by active optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.AppGet]{data=[]models.AppGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/app [get]
func (ctrl *BlueAdminController) GetApps(contx fiber.Ctx) error {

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

	for _, field := range appSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, appSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.AppsPool.Get()
	defer models.AppsPool.Put(itemsPtr)

	// Fetch apps from service
	totalCount, err := ctrl.Svc.GetApps(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetAppByID is a function to get a Apps by ID
// @Summary Get App by ID
// @Description Get app by ID
// @Tags Apps
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param app_id path string true "App ID"
// @Success 200 {object} common.ResponseHTTP[models.AppGet]{data=models.AppGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/app/{app_id} [get]
func (ctrl *BlueAdminController) GetAppByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.App

	// Fetch app from service
	err := ctrl.Svc.GetOneApp(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.AppGetItemPool.Get()
	defer models.AppGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add App to data
// @Summary Add a new App
// @Description Add App
// @Tags Apps
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param app body models.AppPost true "Add App"
// @Success 200 {object} common.ResponseHTTP[models.AppPost]{data=models.AppPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/app [post]
func (ctrl *BlueAdminController) PostApp(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_app := models.AppPostItemPool.Get()
	defer models.AppPostItemPool.Put(posted_app)
	posted_app.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_app); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_app); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.AppPool.Get()
	defer models.AppPool.Put(poolItem)

	// post app from service
	err := ctrl.Svc.CreateApp(contx.Context(), posted_app, poolItem)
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

// Patch App to data
// @Summary Patch App
// @Description Patch App
// @Tags Apps
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param app body models.AppPatch true "Patch App"
// @Param app_id path string true "App ID"
// @Success 200 {object} common.ResponseHTTP[models.AppGet]{data=models.AppPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/app/{app_id} [patch]
func (ctrl *BlueAdminController) PatchApp(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_app := models.AppPatchItemPool.Get()
	defer models.AppPatchItemPool.Put(patch_app)
	patch_app.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_app); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_app); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.AppPool.Get()
	defer models.AppPool.Put(poolItem)

	// patch app from service
	err := ctrl.Svc.UpdateApp(contx.Context(), patch_app, id, poolItem)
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

// DeleteApps function removes a app by ID
// @Summary Remove App by ID
// @Description Remove app by ID
// @Tags Apps
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param app_id path string true "App ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/app/{app_id} [delete]
func (ctrl *BlueAdminController) DeleteApp(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("app_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete app from service
	err := ctrl.Svc.DeleteApp(contx.Context(), id)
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
