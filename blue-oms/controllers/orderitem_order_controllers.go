package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Order
// ##########################################################
// Add Order to OrderItem
// @Summary Add OrderItem to Order
// @Description Add Order OrderItem
// @Tags OrderItemOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param orderitem_id path string true "OrderItem ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitemorder/{order_id}/{orderitem_id} [post]
func (ctrl *BlueOmsController) AddOrderToOrderItem(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddOrderItemToOrder(contx.Context(), orderitem_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Order to  OrderItem."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Order from OrderItem
// @Summary Delete Order
// @Description Delete Order OrderItem
// @Tags OrderItemOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param orderitem_id path string true "OrderItem ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.OrderItemPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitemorder/{order_id}/{orderitem_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderFromOrderItem(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing OrderFromOrderItem
	err := ctrl.Svc.RemoveOrderItemFromOrder(contx.Context(), orderitem_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Order to  OrderItem."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Orders of OrderItem
// @Summary Get OrderItem to Order
// @Description Get Order OrderItem
// @Tags OrderItemOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.OrderGet}
// @Param orderitem_id path string true "OrderItem ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderitemorder/{orderitem_id} [get]
func (ctrl *BlueOmsController) GetOrdersOfOrderItems(contx fiber.Ctx) error {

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
	orderitem_id := contx.Params("orderitem_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetOrderItemOrders(contx.Context(), orderitem_id, pagination, itemsPtr)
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

// Get Orders of OrderItem Not Complement
// @Summary Get OrderItem to Order Complement
// @Description Get Order OrderItem Complement
// @Tags OrderItemOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param orderitem_id path string true "OrderItem ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordernoncomplementorderitem/{orderitem_id} [get]
func (ctrl *BlueOmsController) GetAllOrdersOfOrderItems(contx fiber.Ctx) error {

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch orderitems relations from service
	err := ctrl.Svc.GetAllOrdersForOrderItem(contx.Context(), orderitem_id, itemsPtr)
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

// Get Orders of OrderItem Complement
// @Summary Get OrderItem to Order Not Complement
// @Description Get Order OrderItem Not Complement
// @Tags OrderItemOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param orderitem_id path string true "OrderItem ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordercomplementorderitem/{orderitem_id} [get]
func (ctrl *BlueOmsController) GetOrderComplementOrderItems(contx fiber.Ctx) error {

	// validate path params
	orderitem_id := contx.Params("orderitem_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch orderitems from service
	err := ctrl.Svc.GetAllOrdersorderitemDoesNotHave(contx.Context(), orderitem_id, itemsPtr)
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
