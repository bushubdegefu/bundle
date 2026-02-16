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
// Add Stock to StockMovement
// @Summary Add StockMovement to Stock
// @Description Add Stock StockMovement
// @Tags StockMovementStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param stockmovement_id path string true "StockMovement ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovementstock/{stock_id}/{stockmovement_id} [post]
func (ctrl *BlueInventoryController) AddStockToStockMovement(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddStockMovementToStock(contx.Context(), stockmovement_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Stock to  StockMovement."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Stock from StockMovement
// @Summary Delete Stock
// @Description Delete Stock StockMovement
// @Tags StockMovementStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param stockmovement_id path string true "StockMovement ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.StockMovementPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovementstock/{stock_id}/{stockmovement_id} [delete]
func (ctrl *BlueInventoryController) DeleteStockFromStockMovement(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing StockFromStockMovement
	err := ctrl.Svc.RemoveStockMovementFromStock(contx.Context(), stockmovement_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Stock to  StockMovement."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Stocks of StockMovement
// @Summary Get StockMovement to Stock
// @Description Get Stock StockMovement
// @Tags StockMovementStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.StockGet}
// @Param stockmovement_id path string true "StockMovement ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovementstock/{stockmovement_id} [get]
func (ctrl *BlueInventoryController) GetStocksOfStockMovements(contx fiber.Ctx) error {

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
	stockmovement_id := contx.Params("stockmovement_id")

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
	totalCount, err := ctrl.Svc.GetStockMovementStocks(contx.Context(), stockmovement_id, pagination, itemsPtr)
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

// Get Stocks of StockMovement Not Complement
// @Summary Get StockMovement to Stock Complement
// @Description Get Stock StockMovement Complement
// @Tags StockMovementStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param stockmovement_id path string true "StockMovement ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stocknoncomplementstockmovement/{stockmovement_id} [get]
func (ctrl *BlueInventoryController) GetAllStocksOfStockMovements(contx fiber.Ctx) error {

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch stockmovements relations from service
	err := ctrl.Svc.GetAllStocksForStockMovement(contx.Context(), stockmovement_id, itemsPtr)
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

// Get Stocks of StockMovement Complement
// @Summary Get StockMovement to Stock Not Complement
// @Description Get Stock StockMovement Not Complement
// @Tags StockMovementStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param stockmovement_id path string true "StockMovement ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockcomplementstockmovement/{stockmovement_id} [get]
func (ctrl *BlueInventoryController) GetStockComplementStockMovements(contx fiber.Ctx) error {

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch stockmovements from service
	err := ctrl.Svc.GetAllStocksstockmovementDoesNotHave(contx.Context(), stockmovement_id, itemsPtr)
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
