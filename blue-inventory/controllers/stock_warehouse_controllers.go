package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Warehouse
// ##########################################################
// Add Warehouse to Stock
// @Summary Add Stock to Warehouse
// @Description Add Warehouse Stock
// @Tags StockWarehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse_id path string true "Warehouse ID"
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockwarehouse/{warehouse_id}/{stock_id} [post]
func (ctrl *BlueInventoryController) AddWarehouseToStock(contx fiber.Ctx) error {

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddStockToWarehouse(contx.Context(), stock_id, warehouse_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Warehouse to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Warehouse from Stock
// @Summary Delete Warehouse
// @Description Delete Warehouse Stock
// @Tags StockWarehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param warehouse_id path string true "Warehouse ID"
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.StockPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockwarehouse/{warehouse_id}/{stock_id} [delete]
func (ctrl *BlueInventoryController) DeleteWarehouseFromStock(contx fiber.Ctx) error {

	// validate path params
	warehouse_id := contx.Params("warehouse_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing WarehouseFromStock
	err := ctrl.Svc.RemoveStockFromWarehouse(contx.Context(), stock_id, warehouse_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Warehouse to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Warehouses of Stock
// @Summary Get Stock to Warehouse
// @Description Get Warehouse Stock
// @Tags StockWarehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.WarehouseGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockwarehouse/{stock_id} [get]
func (ctrl *BlueInventoryController) GetWarehousesOfStocks(contx fiber.Ctx) error {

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
	stock_id := contx.Params("stock_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.WarehousesPool.Get()
	defer models.WarehousesPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetStockWarehouses(contx.Context(), stock_id, pagination, itemsPtr)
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

// Get Warehouses of Stock Not Complement
// @Summary Get Stock to Warehouse Complement
// @Description Get Warehouse Stock Complement
// @Tags StockWarehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.WarehouseGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehousenoncomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetAllWarehousesOfStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.WarehousesPool.Get()
	defer models.WarehousesPool.Put(itemsPtr)

	// Fetch stocks relations from service
	err := ctrl.Svc.GetAllWarehousesForStock(contx.Context(), stock_id, itemsPtr)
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

// Get Warehouses of Stock Complement
// @Summary Get Stock to Warehouse Not Complement
// @Description Get Warehouse Stock Not Complement
// @Tags StockWarehouses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.WarehouseGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/warehousecomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetWarehouseComplementStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.WarehousesPool.Get()
	defer models.WarehousesPool.Put(itemsPtr)

	// Fetch stocks from service
	err := ctrl.Svc.GetAllWarehousesstockDoesNotHave(contx.Context(), stock_id, itemsPtr)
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
