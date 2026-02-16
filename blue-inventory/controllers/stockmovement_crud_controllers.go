package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	stockmovementSearchFields = []string{"reference_type", "reference_id"}
)

// GetStockMovements function to get a StockMovements with pagination and searchFields
// @Summary Get StockMovements
// @Description Get StockMovements
// @Tags StockMovements
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param reference_type query string false "Search by reference_type optional field string"
// @Param reference_id query string false "Search by reference_id optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.StockMovementGet]{data=[]models.StockMovementGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovement [get]
func (ctrl *BlueInventoryController) GetStockMovements(contx fiber.Ctx) error {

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

	for _, field := range stockmovementSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, stockmovementSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StockMovementsPool.Get()
	defer models.StockMovementsPool.Put(itemsPtr)

	// Fetch stockmovements from service
	totalCount, err := ctrl.Svc.GetStockMovements(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetStockMovementByID is a function to get a StockMovements by ID
// @Summary Get StockMovement by ID
// @Description Get stockmovement by ID
// @Tags StockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement_id path string true "StockMovement ID"
// @Success 200 {object} common.ResponseHTTP[models.StockMovementGet]{data=models.StockMovementGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovement/{stockmovement_id} [get]
func (ctrl *BlueInventoryController) GetStockMovementByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.StockMovement

	// Fetch stockmovement from service
	err := ctrl.Svc.GetOneStockMovement(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockMovementGetItemPool.Get()
	defer models.StockMovementGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add StockMovement to data
// @Summary Add a new StockMovement
// @Description Add StockMovement
// @Tags StockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement body models.StockMovementPost true "Add StockMovement"
// @Success 200 {object} common.ResponseHTTP[models.StockMovementPost]{data=models.StockMovementPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovement [post]
func (ctrl *BlueInventoryController) PostStockMovement(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_stockmovement := models.StockMovementPostItemPool.Get()
	defer models.StockMovementPostItemPool.Put(posted_stockmovement)
	posted_stockmovement.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_stockmovement); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_stockmovement); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockMovementPool.Get()
	defer models.StockMovementPool.Put(poolItem)

	// post stockmovement from service
	err := ctrl.Svc.CreateStockMovement(contx.Context(), posted_stockmovement, poolItem)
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

// Patch StockMovement to data
// @Summary Patch StockMovement
// @Description Patch StockMovement
// @Tags StockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement body models.StockMovementPatch true "Patch StockMovement"
// @Param stockmovement_id path string true "StockMovement ID"
// @Success 200 {object} common.ResponseHTTP[models.StockMovementGet]{data=models.StockMovementPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovement/{stockmovement_id} [patch]
func (ctrl *BlueInventoryController) PatchStockMovement(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_stockmovement := models.StockMovementPatchItemPool.Get()
	defer models.StockMovementPatchItemPool.Put(patch_stockmovement)
	patch_stockmovement.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_stockmovement); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_stockmovement); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockMovementPool.Get()
	defer models.StockMovementPool.Put(poolItem)

	// patch stockmovement from service
	err := ctrl.Svc.UpdateStockMovement(contx.Context(), patch_stockmovement, id, poolItem)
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

// DeleteStockMovements function removes a stockmovement by ID
// @Summary Remove StockMovement by ID
// @Description Remove stockmovement by ID
// @Tags StockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement_id path string true "StockMovement ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovement/{stockmovement_id} [delete]
func (ctrl *BlueInventoryController) DeleteStockMovement(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("stockmovement_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete stockmovement from service
	err := ctrl.Svc.DeleteStockMovement(contx.Context(), id)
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
