package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Payment
// ##########################################################
// Add Payment to Order
// @Summary Add Order to Payment
// @Description Add Payment Order
// @Tags OrderPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderpayment/{payment_id}/{order_id} [post]
func (ctrl *BlueOmsController) AddPaymentToOrder(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddOrderToPayment(contx.Context(), order_id, payment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Payment to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Payment from Order
// @Summary Delete Payment
// @Description Delete Payment Order
// @Tags OrderPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.OrderPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderpayment/{payment_id}/{order_id} [delete]
func (ctrl *BlueOmsController) DeletePaymentFromOrder(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing PaymentFromOrder
	err := ctrl.Svc.RemoveOrderFromPayment(contx.Context(), order_id, payment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Payment to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Payments of Order
// @Summary Get Order to Payment
// @Description Get Payment Order
// @Tags OrderPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.PaymentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/orderpayment/{order_id} [get]
func (ctrl *BlueOmsController) GetPaymentsOfOrders(contx fiber.Ctx) error {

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
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetOrderPayments(contx.Context(), order_id, pagination, itemsPtr)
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

// Get Payments of Order Not Complement
// @Summary Get Order to Payment Complement
// @Description Get Payment Order Complement
// @Tags OrderPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.PaymentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentnoncomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetAllPaymentsOfOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// Fetch orders relations from service
	err := ctrl.Svc.GetAllPaymentsForOrder(contx.Context(), order_id, itemsPtr)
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

// Get Payments of Order Complement
// @Summary Get Order to Payment Not Complement
// @Description Get Payment Order Not Complement
// @Tags OrderPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.PaymentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentcomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetPaymentComplementOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// Fetch orders from service
	err := ctrl.Svc.GetAllPaymentsorderDoesNotHave(contx.Context(), order_id, itemsPtr)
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
