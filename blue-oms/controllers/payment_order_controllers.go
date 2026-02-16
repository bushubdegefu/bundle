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
// Add Order to Payment
// @Summary Add Payment to Order
// @Description Add Order Payment
// @Tags PaymentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentorder/{order_id}/{payment_id} [post]
func (ctrl *BlueOmsController) AddOrderToPayment(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddPaymentToOrder(contx.Context(), payment_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Order to  Payment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Order from Payment
// @Summary Delete Order
// @Description Delete Order Payment
// @Tags PaymentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.PaymentPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentorder/{order_id}/{payment_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderFromPayment(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing OrderFromPayment
	err := ctrl.Svc.RemovePaymentFromOrder(contx.Context(), payment_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Order to  Payment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Orders of Payment
// @Summary Get Payment to Order
// @Description Get Order Payment
// @Tags PaymentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.OrderGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentorder/{payment_id} [get]
func (ctrl *BlueOmsController) GetOrdersOfPayments(contx fiber.Ctx) error {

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
	payment_id := contx.Params("payment_id")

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
	totalCount, err := ctrl.Svc.GetPaymentOrders(contx.Context(), payment_id, pagination, itemsPtr)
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

// Get Orders of Payment Not Complement
// @Summary Get Payment to Order Complement
// @Description Get Order Payment Complement
// @Tags PaymentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordernoncomplementpayment/{payment_id} [get]
func (ctrl *BlueOmsController) GetAllOrdersOfPayments(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch payments relations from service
	err := ctrl.Svc.GetAllOrdersForPayment(contx.Context(), payment_id, itemsPtr)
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

// Get Orders of Payment Complement
// @Summary Get Payment to Order Not Complement
// @Description Get Order Payment Not Complement
// @Tags PaymentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordercomplementpayment/{payment_id} [get]
func (ctrl *BlueOmsController) GetOrderComplementPayments(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch payments from service
	err := ctrl.Svc.GetAllOrderspaymentDoesNotHave(contx.Context(), payment_id, itemsPtr)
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
