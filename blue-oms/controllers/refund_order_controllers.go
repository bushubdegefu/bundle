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
// Add Order to Refund
// @Summary Add Refund to Order
// @Description Add Order Refund
// @Tags RefundOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundorder/{order_id}/{refund_id} [post]
func (ctrl *BlueOmsController) AddOrderToRefund(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddRefundToOrder(contx.Context(), refund_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Order to  Refund."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Order from Refund
// @Summary Delete Order
// @Description Delete Order Refund
// @Tags RefundOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param refund_id path string true "Refund ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.RefundPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundorder/{order_id}/{refund_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderFromRefund(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing OrderFromRefund
	err := ctrl.Svc.RemoveRefundFromOrder(contx.Context(), refund_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Order to  Refund."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Orders of Refund
// @Summary Get Refund to Order
// @Description Get Order Refund
// @Tags RefundOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.OrderGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundorder/{refund_id} [get]
func (ctrl *BlueOmsController) GetOrdersOfRefunds(contx fiber.Ctx) error {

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
	refund_id := contx.Params("refund_id")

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
	totalCount, err := ctrl.Svc.GetRefundOrders(contx.Context(), refund_id, pagination, itemsPtr)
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

// Get Orders of Refund Not Complement
// @Summary Get Refund to Order Complement
// @Description Get Order Refund Complement
// @Tags RefundOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordernoncomplementrefund/{refund_id} [get]
func (ctrl *BlueOmsController) GetAllOrdersOfRefunds(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch refunds relations from service
	err := ctrl.Svc.GetAllOrdersForRefund(contx.Context(), refund_id, itemsPtr)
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

// Get Orders of Refund Complement
// @Summary Get Refund to Order Not Complement
// @Description Get Order Refund Not Complement
// @Tags RefundOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordercomplementrefund/{refund_id} [get]
func (ctrl *BlueOmsController) GetOrderComplementRefunds(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch refunds from service
	err := ctrl.Svc.GetAllOrdersrefundDoesNotHave(contx.Context(), refund_id, itemsPtr)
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
