package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	productSearchFields = []string{"sku", "name"}
)

// GetProducts function to get a Products with pagination and searchFields
// @Summary Get Products
// @Description Get Products
// @Tags Products
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param sku query string false "Search by sku optional field string"
// @Param name query string false "Search by name optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.ProductGet]{data=[]models.ProductGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/product [get]
func (ctrl *BlueInventoryController) GetProducts(contx fiber.Ctx) error {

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

	for _, field := range productSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, productSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ProductsPool.Get()
	defer models.ProductsPool.Put(itemsPtr)

	// Fetch products from service
	totalCount, err := ctrl.Svc.GetProducts(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetProductByID is a function to get a Products by ID
// @Summary Get Product by ID
// @Description Get product by ID
// @Tags Products
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product_id path string true "Product ID"
// @Success 200 {object} common.ResponseHTTP[models.ProductGet]{data=models.ProductGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/product/{product_id} [get]
func (ctrl *BlueInventoryController) GetProductByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Product

	// Fetch product from service
	err := ctrl.Svc.GetOneProduct(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ProductGetItemPool.Get()
	defer models.ProductGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Product to data
// @Summary Add a new Product
// @Description Add Product
// @Tags Products
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product body models.ProductPost true "Add Product"
// @Success 200 {object} common.ResponseHTTP[models.ProductPost]{data=models.ProductPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/product [post]
func (ctrl *BlueInventoryController) PostProduct(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_product := models.ProductPostItemPool.Get()
	defer models.ProductPostItemPool.Put(posted_product)
	posted_product.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_product); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_product); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ProductPool.Get()
	defer models.ProductPool.Put(poolItem)

	// post product from service
	err := ctrl.Svc.CreateProduct(contx.Context(), posted_product, poolItem)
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

// Patch Product to data
// @Summary Patch Product
// @Description Patch Product
// @Tags Products
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product body models.ProductPatch true "Patch Product"
// @Param product_id path string true "Product ID"
// @Success 200 {object} common.ResponseHTTP[models.ProductGet]{data=models.ProductPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/product/{product_id} [patch]
func (ctrl *BlueInventoryController) PatchProduct(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_product := models.ProductPatchItemPool.Get()
	defer models.ProductPatchItemPool.Put(patch_product)
	patch_product.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("product_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_product); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_product); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ProductPool.Get()
	defer models.ProductPool.Put(poolItem)

	// patch product from service
	err := ctrl.Svc.UpdateProduct(contx.Context(), patch_product, id, poolItem)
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

// DeleteProducts function removes a product by ID
// @Summary Remove Product by ID
// @Description Remove product by ID
// @Tags Products
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param product_id path string true "Product ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_inventory/product/{product_id} [delete]
func (ctrl *BlueInventoryController) DeleteProduct(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("product_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete product from service
	err := ctrl.Svc.DeleteProduct(contx.Context(), id)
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
