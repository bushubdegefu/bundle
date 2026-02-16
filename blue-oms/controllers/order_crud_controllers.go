package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	orderSearchFields = []string{"order_number", "status", "payment_status"}
)

// GetOrders function to get a Orders with pagination and searchFields
// @Summary Get Orders
// @Description Get Orders
// @Tags Orders
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param order_number query string false "Search by order_number optional field string"
// @Param status query string false "Search by status optional field string"
// @Param payment_status query string false "Search by payment_status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.OrderGet]{data=[]models.OrderGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/order [get]
func (ctrl *BlueOmsController) GetOrders(contx fiber.Ctx) error {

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

	for _, field := range orderSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, orderSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch orders from service
	totalCount, err := ctrl.Svc.GetOrders(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetOrderByID is a function to get a Orders by ID
// @Summary Get Order by ID
// @Description Get order by ID
// @Tags Orders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[models.OrderGet]{data=models.OrderGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/order/{order_id} [get]
func (ctrl *BlueOmsController) GetOrderByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Order

	// Fetch order from service
	err := ctrl.Svc.GetOneOrder(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderGetItemPool.Get()
	defer models.OrderGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Order to data
// @Summary Add a new Order
// @Description Add Order
// @Tags Orders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order body models.OrderPost true "Add Order"
// @Success 200 {object} common.ResponseHTTP[models.OrderPost]{data=models.OrderPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/order [post]
func (ctrl *BlueOmsController) PostOrder(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_order := models.OrderPostItemPool.Get()
	defer models.OrderPostItemPool.Put(posted_order)
	posted_order.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_order); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_order); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderPool.Get()
	defer models.OrderPool.Put(poolItem)

	// post order from service
	err := ctrl.Svc.CreateOrder(contx.Context(), posted_order, poolItem)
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

// Patch Order to data
// @Summary Patch Order
// @Description Patch Order
// @Tags Orders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order body models.OrderPatch true "Patch Order"
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[models.OrderGet]{data=models.OrderPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/order/{order_id} [patch]
func (ctrl *BlueOmsController) PatchOrder(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_order := models.OrderPatchItemPool.Get()
	defer models.OrderPatchItemPool.Put(patch_order)
	patch_order.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_order); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_order); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderPool.Get()
	defer models.OrderPool.Put(poolItem)

	// patch order from service
	err := ctrl.Svc.UpdateOrder(contx.Context(), patch_order, id, poolItem)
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

// DeleteOrders function removes a order by ID
// @Summary Remove Order by ID
// @Description Remove order by ID
// @Tags Orders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/order/{order_id} [delete]
func (ctrl *BlueOmsController) DeleteOrder(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("order_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete order from service
	err := ctrl.Svc.DeleteOrder(contx.Context(), id)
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
