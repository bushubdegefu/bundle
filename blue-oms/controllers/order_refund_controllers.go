package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Refund
// ##########################################################
// Add Refund to Order
// @Summary Add Order to Refund
// @Description Add Refund Order
// @Tags OrderRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderrefund/{refund_id}/{order_id} [post]
func (ctrl *BlueOmsController) AddRefundToOrder(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddOrderToRefund(contx.Context(), order_id, refund_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Refund to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Refund from Order
// @Summary Delete Refund
// @Description Delete Refund Order
// @Tags OrderRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.OrderPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderrefund/{refund_id}/{order_id} [delete]
func (ctrl *BlueOmsController) DeleteRefundFromOrder(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing RefundFromOrder
	err := ctrl.Svc.RemoveOrderFromRefund(contx.Context(), order_id, refund_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Refund to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Refunds of Order
// @Summary Get Order to Refund
// @Description Get Refund Order
// @Tags OrderRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.RefundGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderrefund/{order_id} [get]
func (ctrl *BlueOmsController) GetRefundsOfOrders(contx fiber.Ctx) error {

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
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetOrderRefunds(contx.Context(), order_id, pagination, itemsPtr)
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

// Get Refunds of Order Not Complement
// @Summary Get Order to Refund Complement
// @Description Get Refund Order Complement
// @Tags OrderRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.RefundGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundnoncomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetAllRefundsOfOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// Fetch orders relations from service
	err := ctrl.Svc.GetAllRefundsForOrder(contx.Context(), order_id, itemsPtr)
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

// Get Refunds of Order Complement
// @Summary Get Order to Refund Not Complement
// @Description Get Refund Order Not Complement
// @Tags OrderRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.RefundGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundcomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetRefundComplementOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// Fetch orders from service
	err := ctrl.Svc.GetAllRefundsorderDoesNotHave(contx.Context(), order_id, itemsPtr)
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
