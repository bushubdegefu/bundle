package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	stockSearchFields = []string{}
)

// GetStocks function to get a Stocks with pagination and searchFields
// @Summary Get Stocks
// @Description Get Stocks
// @Tags Stocks
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[[]models.StockGet]{data=[]models.StockGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stock [get]
func (ctrl *BlueInventoryController) GetStocks(contx fiber.Ctx) error {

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

	for _, field := range stockSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, stockSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch stocks from service
	totalCount, err := ctrl.Svc.GetStocks(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetStockByID is a function to get a Stocks by ID
// @Summary Get Stock by ID
// @Description Get stock by ID
// @Tags Stocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[models.StockGet]{data=models.StockGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetStockByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Stock

	// Fetch stock from service
	err := ctrl.Svc.GetOneStock(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockGetItemPool.Get()
	defer models.StockGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Stock to data
// @Summary Add a new Stock
// @Description Add Stock
// @Tags Stocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock body models.StockPost true "Add Stock"
// @Success 200 {object} common.ResponseHTTP[models.StockPost]{data=models.StockPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stock [post]
func (ctrl *BlueInventoryController) PostStock(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_stock := models.StockPostItemPool.Get()
	defer models.StockPostItemPool.Put(posted_stock)
	posted_stock.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_stock); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_stock); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockPool.Get()
	defer models.StockPool.Put(poolItem)

	// post stock from service
	err := ctrl.Svc.CreateStock(contx.Context(), posted_stock, poolItem)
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

// Patch Stock to data
// @Summary Patch Stock
// @Description Patch Stock
// @Tags Stocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock body models.StockPatch true "Patch Stock"
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[models.StockGet]{data=models.StockPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stock/{stock_id} [patch]
func (ctrl *BlueInventoryController) PatchStock(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_stock := models.StockPatchItemPool.Get()
	defer models.StockPatchItemPool.Put(patch_stock)
	patch_stock.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_stock); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_stock); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.StockPool.Get()
	defer models.StockPool.Put(poolItem)

	// patch stock from service
	err := ctrl.Svc.UpdateStock(contx.Context(), patch_stock, id, poolItem)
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

// DeleteStocks function removes a stock by ID
// @Summary Remove Stock by ID
// @Description Remove stock by ID
// @Tags Stocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stock/{stock_id} [delete]
func (ctrl *BlueInventoryController) DeleteStock(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("stock_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete stock from service
	err := ctrl.Svc.DeleteStock(contx.Context(), id)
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
