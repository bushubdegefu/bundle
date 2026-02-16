package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	orderitemSearchFields = []string{"order_id", "product_id"}
)

// GetOrderItems function to get a OrderItems with pagination and searchFields
// @Summary Get OrderItems
// @Description Get OrderItems
// @Tags OrderItems
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param order_id query string false "Search by order_id optional field string"
// @Param product_id query string false "Search by product_id optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.OrderItemGet]{data=[]models.OrderItemGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitem [get]
func (ctrl *BlueOmsController) GetOrderItems(contx fiber.Ctx) error {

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

	for _, field := range orderitemSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, orderitemSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrderItemsPool.Get()
	defer models.OrderItemsPool.Put(itemsPtr)

	// Fetch orderitems from service
	totalCount, err := ctrl.Svc.GetOrderItems(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetOrderItemByID is a function to get a OrderItems by ID
// @Summary Get OrderItem by ID
// @Description Get orderitem by ID
// @Tags OrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem_id path string true "OrderItem ID"
// @Success 200 {object} common.ResponseHTTP[models.OrderItemGet]{data=models.OrderItemGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitem/{orderitem_id} [get]
func (ctrl *BlueOmsController) GetOrderItemByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.OrderItem

	// Fetch orderitem from service
	err := ctrl.Svc.GetOneOrderItem(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderItemGetItemPool.Get()
	defer models.OrderItemGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add OrderItem to data
// @Summary Add a new OrderItem
// @Description Add OrderItem
// @Tags OrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem body models.OrderItemPost true "Add OrderItem"
// @Success 200 {object} common.ResponseHTTP[models.OrderItemPost]{data=models.OrderItemPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitem [post]
func (ctrl *BlueOmsController) PostOrderItem(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_orderitem := models.OrderItemPostItemPool.Get()
	defer models.OrderItemPostItemPool.Put(posted_orderitem)
	posted_orderitem.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_orderitem); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_orderitem); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderItemPool.Get()
	defer models.OrderItemPool.Put(poolItem)

	// post orderitem from service
	err := ctrl.Svc.CreateOrderItem(contx.Context(), posted_orderitem, poolItem)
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

// Patch OrderItem to data
// @Summary Patch OrderItem
// @Description Patch OrderItem
// @Tags OrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem body models.OrderItemPatch true "Patch OrderItem"
// @Param orderitem_id path string true "OrderItem ID"
// @Success 200 {object} common.ResponseHTTP[models.OrderItemGet]{data=models.OrderItemPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitem/{orderitem_id} [patch]
func (ctrl *BlueOmsController) PatchOrderItem(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_orderitem := models.OrderItemPatchItemPool.Get()
	defer models.OrderItemPatchItemPool.Put(patch_orderitem)
	patch_orderitem.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_orderitem); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_orderitem); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.OrderItemPool.Get()
	defer models.OrderItemPool.Put(poolItem)

	// patch orderitem from service
	err := ctrl.Svc.UpdateOrderItem(contx.Context(), patch_orderitem, id, poolItem)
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

// DeleteOrderItems function removes a orderitem by ID
// @Summary Remove OrderItem by ID
// @Description Remove orderitem by ID
// @Tags OrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem_id path string true "OrderItem ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitem/{orderitem_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderItem(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("orderitem_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete orderitem from service
	err := ctrl.Svc.DeleteOrderItem(contx.Context(), id)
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
