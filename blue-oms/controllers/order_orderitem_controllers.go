package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to OrderItem
// ##########################################################
// Add OrderItem to Order
// @Summary Add Order to OrderItem
// @Description Add OrderItem Order
// @Tags OrderOrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem_id path string true "OrderItem ID"
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderorderitem/{orderitem_id}/{order_id} [post]
func (ctrl *BlueOmsController) AddOrderItemToOrder(contx fiber.Ctx) error {

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddOrderToOrderItem(contx.Context(), order_id, orderitem_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added OrderItem to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete OrderItem from Order
// @Summary Delete OrderItem
// @Description Delete OrderItem Order
// @Tags OrderOrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param orderitem_id path string true "OrderItem ID"
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.OrderPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderorderitem/{orderitem_id}/{order_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderItemFromOrder(contx fiber.Ctx) error {

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing OrderItemFromOrder
	err := ctrl.Svc.RemoveOrderFromOrderItem(contx.Context(), order_id, orderitem_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing OrderItem to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get OrderItems of Order
// @Summary Get Order to OrderItem
// @Description Get OrderItem Order
// @Tags OrderOrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.OrderItemGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderorderitem/{order_id} [get]
func (ctrl *BlueOmsController) GetOrderItemsOfOrders(contx fiber.Ctx) error {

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
	order_id := contx.Params("order_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrderItemsPool.Get()
	defer models.OrderItemsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetOrderOrderItems(contx.Context(), order_id, pagination, itemsPtr)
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

// Get OrderItems of Order Not Complement
// @Summary Get Order to OrderItem Complement
// @Description Get OrderItem Order Complement
// @Tags OrderOrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderItemGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitemnoncomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetAllOrderItemsOfOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrderItemsPool.Get()
	defer models.OrderItemsPool.Put(itemsPtr)

	// Fetch orders relations from service
	err := ctrl.Svc.GetAllOrderItemsForOrder(contx.Context(), order_id, itemsPtr)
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

// Get OrderItems of Order Complement
// @Summary Get Order to OrderItem Not Complement
// @Description Get OrderItem Order Not Complement
// @Tags OrderOrderItems
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderItemGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitemcomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetOrderItemComplementOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrderItemsPool.Get()
	defer models.OrderItemsPool.Put(itemsPtr)

	// Fetch orders from service
	err := ctrl.Svc.GetAllOrderItemsorderDoesNotHave(contx.Context(), order_id, itemsPtr)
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
