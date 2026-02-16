package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Product
// ##########################################################
// Add Product to Stock
// @Summary Add Stock to Product
// @Description Add Product Stock
// @Tags StockProducts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product_id path string true "Product ID"
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockproduct/{product_id}/{stock_id} [post]
func (ctrl *BlueInventoryController) AddProductToStock(contx fiber.Ctx) error {

	// validate path params
	product_id := contx.Params("product_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddStockToProduct(contx.Context(), stock_id, product_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Product to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Product from Stock
// @Summary Delete Product
// @Description Delete Product Stock
// @Tags StockProducts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product_id path string true "Product ID"
// @Param stock_id path string true "Stock ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.StockPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockproduct/{product_id}/{stock_id} [delete]
func (ctrl *BlueInventoryController) DeleteProductFromStock(contx fiber.Ctx) error {

	// validate path params
	product_id := contx.Params("product_id")

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing ProductFromStock
	err := ctrl.Svc.RemoveStockFromProduct(contx.Context(), stock_id, product_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Product to  Stock."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Products of Stock
// @Summary Get Stock to Product
// @Description Get Product Stock
// @Tags StockProducts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.ProductGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/stockproduct/{stock_id} [get]
func (ctrl *BlueInventoryController) GetProductsOfStocks(contx fiber.Ctx) error {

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
	itemsPtr := models.ProductsPool.Get()
	defer models.ProductsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetStockProducts(contx.Context(), stock_id, pagination, itemsPtr)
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

// Get Products of Stock Not Complement
// @Summary Get Stock to Product Complement
// @Description Get Product Stock Complement
// @Tags StockProducts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ProductGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/productnoncomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetAllProductsOfStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ProductsPool.Get()
	defer models.ProductsPool.Put(itemsPtr)

	// Fetch stocks relations from service
	err := ctrl.Svc.GetAllProductsForStock(contx.Context(), stock_id, itemsPtr)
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

// Get Products of Stock Complement
// @Summary Get Stock to Product Not Complement
// @Description Get Product Stock Not Complement
// @Tags StockProducts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ProductGet}
// @Param stock_id path string true "Stock ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/productcomplementstock/{stock_id} [get]
func (ctrl *BlueInventoryController) GetProductComplementStocks(contx fiber.Ctx) error {

	// validate path params
	stock_id := contx.Params("stock_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ProductsPool.Get()
	defer models.ProductsPool.Put(itemsPtr)

	// Fetch stocks from service
	err := ctrl.Svc.GetAllProductsstockDoesNotHave(contx.Context(), stock_id, itemsPtr)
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
