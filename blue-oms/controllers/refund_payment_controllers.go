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
// Add Payment to Refund
// @Summary Add Refund to Payment
// @Description Add Payment Refund
// @Tags RefundPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundpayment/{payment_id}/{refund_id} [post]
func (ctrl *BlueOmsController) AddPaymentToRefund(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddRefundToPayment(contx.Context(), refund_id, payment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Payment to  Refund."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Payment from Refund
// @Summary Delete Payment
// @Description Delete Payment Refund
// @Tags RefundPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Param refund_id path string true "Refund ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.RefundPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundpayment/{payment_id}/{refund_id} [delete]
func (ctrl *BlueOmsController) DeletePaymentFromRefund(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing PaymentFromRefund
	err := ctrl.Svc.RemoveRefundFromPayment(contx.Context(), refund_id, payment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Payment to  Refund."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Payments of Refund
// @Summary Get Refund to Payment
// @Description Get Payment Refund
// @Tags RefundPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.PaymentGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundpayment/{refund_id} [get]
func (ctrl *BlueOmsController) GetPaymentsOfRefunds(contx fiber.Ctx) error {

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
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetRefundPayments(contx.Context(), refund_id, pagination, itemsPtr)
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

// Get Payments of Refund Not Complement
// @Summary Get Refund to Payment Complement
// @Description Get Payment Refund Complement
// @Tags RefundPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.PaymentGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentnoncomplementrefund/{refund_id} [get]
func (ctrl *BlueOmsController) GetAllPaymentsOfRefunds(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// Fetch refunds relations from service
	err := ctrl.Svc.GetAllPaymentsForRefund(contx.Context(), refund_id, itemsPtr)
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

// Get Payments of Refund Complement
// @Summary Get Refund to Payment Not Complement
// @Description Get Payment Refund Not Complement
// @Tags RefundPayments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.PaymentGet}
// @Param refund_id path string true "Refund ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentcomplementrefund/{refund_id} [get]
func (ctrl *BlueOmsController) GetPaymentComplementRefunds(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// Fetch refunds from service
	err := ctrl.Svc.GetAllPaymentsrefundDoesNotHave(contx.Context(), refund_id, itemsPtr)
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
