package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Stock
// ##########################################################
// Add Stock to Warehouse
// @Summary Add Warehouse to Stock
// @Description Add Stock Warehouse
// @Tags WarehouseStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param warehouse_id path string true "Warehouse ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehousestock/{stock_id}/{warehouse_id} [post]
func (ctrl *BlueInventoryController) AddStockToWarehouse(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddWarehouseToStock(contx.Context(), warehouse_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Stock to  Warehouse."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Stock from Warehouse
// @Summary Delete Stock
// @Description Delete Stock Warehouse
// @Tags WarehouseStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param warehouse_id path string true "Warehouse ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.WarehousePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehousestock/{stock_id}/{warehouse_id} [delete]
func (ctrl *BlueInventoryController) DeleteStockFromWarehouse(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing StockFromWarehouse
	err := ctrl.Svc.RemoveWarehouseFromStock(contx.Context(), warehouse_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Stock to  Warehouse."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Stocks of Warehouse
// @Summary Get Warehouse to Stock
// @Description Get Stock Warehouse
// @Tags WarehouseStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.StockGet}
// @Param warehouse_id path string true "Warehouse ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehousestock/{warehouse_id} [get]
func (ctrl *BlueInventoryController) GetStocksOfWarehouses(contx fiber.Ctx) error {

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
	warehouse_id := contx.Params("warehouse_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetWarehouseStocks(contx.Context(), warehouse_id, pagination, itemsPtr)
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

// Get Stocks of Warehouse Not Complement
// @Summary Get Warehouse to Stock Complement
// @Description Get Stock Warehouse Complement
// @Tags WarehouseStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param warehouse_id path string true "Warehouse ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stocknoncomplementwarehouse/{warehouse_id} [get]
func (ctrl *BlueInventoryController) GetAllStocksOfWarehouses(contx fiber.Ctx) error {

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch warehouses relations from service
	err := ctrl.Svc.GetAllStocksForWarehouse(contx.Context(), warehouse_id, itemsPtr)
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

// Get Stocks of Warehouse Complement
// @Summary Get Warehouse to Stock Not Complement
// @Description Get Stock Warehouse Not Complement
// @Tags WarehouseStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param warehouse_id path string true "Warehouse ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockcomplementwarehouse/{warehouse_id} [get]
func (ctrl *BlueInventoryController) GetStockComplementWarehouses(contx fiber.Ctx) error {

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch warehouses from service
	err := ctrl.Svc.GetAllStockswarehouseDoesNotHave(contx.Context(), warehouse_id, itemsPtr)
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
