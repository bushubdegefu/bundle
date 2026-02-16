package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	warehouseSearchFields = []string{"name", "location"}
)

// GetWarehouses function to get a Warehouses with pagination and searchFields
// @Summary Get Warehouses
// @Description Get Warehouses
// @Tags Warehouses
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param location query string false "Search by location optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.WarehouseGet]{data=[]models.WarehouseGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehouse [get]
func (ctrl *BlueInventoryController) GetWarehouses(contx fiber.Ctx) error {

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

	for _, field := range warehouseSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, warehouseSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.WarehousesPool.Get()
	defer models.WarehousesPool.Put(itemsPtr)

	// Fetch warehouses from service
	totalCount, err := ctrl.Svc.GetWarehouses(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetWarehouseByID is a function to get a Warehouses by ID
// @Summary Get Warehouse by ID
// @Description Get warehouse by ID
// @Tags Warehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse_id path string true "Warehouse ID"
// @Success 200 {object} common.ResponseHTTP[models.WarehouseGet]{data=models.WarehouseGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehouse/{warehouse_id} [get]
func (ctrl *BlueInventoryController) GetWarehouseByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Warehouse

	// Fetch warehouse from service
	err := ctrl.Svc.GetOneWarehouse(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.WarehouseGetItemPool.Get()
	defer models.WarehouseGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Warehouse to data
// @Summary Add a new Warehouse
// @Description Add Warehouse
// @Tags Warehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse body models.WarehousePost true "Add Warehouse"
// @Success 200 {object} common.ResponseHTTP[models.WarehousePost]{data=models.WarehousePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehouse [post]
func (ctrl *BlueInventoryController) PostWarehouse(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_warehouse := models.WarehousePostItemPool.Get()
	defer models.WarehousePostItemPool.Put(posted_warehouse)
	posted_warehouse.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_warehouse); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_warehouse); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.WarehousePool.Get()
	defer models.WarehousePool.Put(poolItem)

	// post warehouse from service
	err := ctrl.Svc.CreateWarehouse(contx.Context(), posted_warehouse, poolItem)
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

// Patch Warehouse to data
// @Summary Patch Warehouse
// @Description Patch Warehouse
// @Tags Warehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse body models.WarehousePatch true "Patch Warehouse"
// @Param warehouse_id path string true "Warehouse ID"
// @Success 200 {object} common.ResponseHTTP[models.WarehouseGet]{data=models.WarehousePatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehouse/{warehouse_id} [patch]
func (ctrl *BlueInventoryController) PatchWarehouse(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_warehouse := models.WarehousePatchItemPool.Get()
	defer models.WarehousePatchItemPool.Put(patch_warehouse)
	patch_warehouse.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_warehouse); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_warehouse); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.WarehousePool.Get()
	defer models.WarehousePool.Put(poolItem)

	// patch warehouse from service
	err := ctrl.Svc.UpdateWarehouse(contx.Context(), patch_warehouse, id, poolItem)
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

// DeleteWarehouses function removes a warehouse by ID
// @Summary Remove Warehouse by ID
// @Description Remove warehouse by ID
// @Tags Warehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse_id path string true "Warehouse ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehouse/{warehouse_id} [delete]
func (ctrl *BlueInventoryController) DeleteWarehouse(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("warehouse_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete warehouse from service
	err := ctrl.Svc.DeleteWarehouse(contx.Context(), id)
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
