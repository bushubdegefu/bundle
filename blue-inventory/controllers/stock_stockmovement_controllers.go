package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to StockMovement
// ##########################################################
// Add StockMovement to Stock
// @Summary Add Stock to StockMovement
// @Description Add StockMovement Stock
// @Tags StockStockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement_id path string true "StockMovement ID"
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockstockmovement/{stockmovement_id}/{stock_id} [post]
func (ctrl *BlueInventoryController) AddStockMovementToStock(contx fiber.Ctx) error {

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddStockToStockMovement(contx.Context(), stock_id, stockmovement_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added StockMovement to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete StockMovement from Stock
// @Summary Delete StockMovement
// @Description Delete StockMovement Stock
// @Tags StockStockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stockmovement_id path string true "StockMovement ID"
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.StockPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockstockmovement/{stockmovement_id}/{stock_id} [delete]
func (ctrl *BlueInventoryController) DeleteStockMovementFromStock(contx fiber.Ctx) error {

	// validate path params
	stockmovement_id := contx.Params("stockmovement_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing StockMovementFromStock
	err := ctrl.Svc.RemoveStockFromStockMovement(contx.Context(), stock_id, stockmovement_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing StockMovement to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get StockMovements of Stock
// @Summary Get Stock to StockMovement
// @Description Get StockMovement Stock
// @Tags StockStockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.StockMovementGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockstockmovement/{stock_id} [get]
func (ctrl *BlueInventoryController) GetStockMovementsOfStocks(contx fiber.Ctx) error {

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
	itemsPtr := models.StockMovementsPool.Get()
	defer models.StockMovementsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetStockStockMovements(contx.Context(), stock_id, pagination, itemsPtr)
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

// Get StockMovements of Stock Not Complement
// @Summary Get Stock to StockMovement Complement
// @Description Get StockMovement Stock Complement
// @Tags StockStockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockMovementGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovementnoncomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetAllStockMovementsOfStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StockMovementsPool.Get()
	defer models.StockMovementsPool.Put(itemsPtr)

	// Fetch stocks relations from service
	err := ctrl.Svc.GetAllStockMovementsForStock(contx.Context(), stock_id, itemsPtr)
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

// Get StockMovements of Stock Complement
// @Summary Get Stock to StockMovement Not Complement
// @Description Get StockMovement Stock Not Complement
// @Tags StockStockMovements
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockMovementGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockmovementcomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetStockMovementComplementStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StockMovementsPool.Get()
	defer models.StockMovementsPool.Put(itemsPtr)

	// Fetch stocks from service
	err := ctrl.Svc.GetAllStockMovementsstockDoesNotHave(contx.Context(), stock_id, itemsPtr)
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
