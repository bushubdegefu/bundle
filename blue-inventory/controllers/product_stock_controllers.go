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
// Add Stock to Product
// @Summary Add Product to Stock
// @Description Add Stock Product
// @Tags ProductStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param product_id path string true "Product ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/productstock/{stock_id}/{product_id} [post]
func (ctrl *BlueInventoryController) AddStockToProduct(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	product_id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddProductToStock(contx.Context(), product_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Stock to  Product."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Stock from Product
// @Summary Delete Stock
// @Description Delete Stock Product
// @Tags ProductStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param stock_id path string true "Stock ID"
// @Param product_id path string true "Product ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.ProductPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/productstock/{stock_id}/{product_id} [delete]
func (ctrl *BlueInventoryController) DeleteStockFromProduct(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// validate path params
	product_id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing StockFromProduct
	err := ctrl.Svc.RemoveProductFromStock(contx.Context(), product_id, stock_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Stock to  Product."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Stocks of Product
// @Summary Get Product to Stock
// @Description Get Stock Product
// @Tags ProductStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.StockGet}
// @Param product_id path string true "Product ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/productstock/{product_id} [get]
func (ctrl *BlueInventoryController) GetStocksOfProducts(contx fiber.Ctx) error {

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
	product_id := contx.Params("product_id")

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
	totalCount, err := ctrl.Svc.GetProductStocks(contx.Context(), product_id, pagination, itemsPtr)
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

// Get Stocks of Product Not Complement
// @Summary Get Product to Stock Complement
// @Description Get Stock Product Complement
// @Tags ProductStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param product_id path string true "Product ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stocknoncomplementproduct/{product_id} [get]
func (ctrl *BlueInventoryController) GetAllStocksOfProducts(contx fiber.Ctx) error {

	// validate path params
	product_id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch products relations from service
	err := ctrl.Svc.GetAllStocksForProduct(contx.Context(), product_id, itemsPtr)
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

// Get Stocks of Product Complement
// @Summary Get Product to Stock Not Complement
// @Description Get Stock Product Not Complement
// @Tags ProductStocks
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.StockGet}
// @Param product_id path string true "Product ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockcomplementproduct/{product_id} [get]
func (ctrl *BlueInventoryController) GetStockComplementProducts(contx fiber.Ctx) error {

	// validate path params
	product_id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.StocksPool.Get()
	defer models.StocksPool.Put(itemsPtr)

	// Fetch products from service
	err := ctrl.Svc.GetAllStocksproductDoesNotHave(contx.Context(), product_id, itemsPtr)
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
