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
// Add Refund to Payment
// @Summary Add Payment to Refund
// @Description Add Refund Payment
// @Tags PaymentRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentrefund/{refund_id}/{payment_id} [post]
func (ctrl *BlueOmsController) AddRefundToPayment(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddPaymentToRefund(contx.Context(), payment_id, refund_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Refund to  Payment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Refund from Payment
// @Summary Delete Refund
// @Description Delete Refund Payment
// @Tags PaymentRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.PaymentPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentrefund/{refund_id}/{payment_id} [delete]
func (ctrl *BlueOmsController) DeleteRefundFromPayment(contx fiber.Ctx) error {

	// validate path params
	refund_id := contx.Params("refund_id")

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing RefundFromPayment
	err := ctrl.Svc.RemovePaymentFromRefund(contx.Context(), payment_id, refund_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Refund to  Payment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Refunds of Payment
// @Summary Get Payment to Refund
// @Description Get Refund Payment
// @Tags PaymentRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.RefundGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/paymentrefund/{payment_id} [get]
func (ctrl *BlueOmsController) GetRefundsOfPayments(contx fiber.Ctx) error {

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
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetPaymentRefunds(contx.Context(), payment_id, pagination, itemsPtr)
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

// Get Refunds of Payment Not Complement
// @Summary Get Payment to Refund Complement
// @Description Get Refund Payment Complement
// @Tags PaymentRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.RefundGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundnoncomplementpayment/{payment_id} [get]
func (ctrl *BlueOmsController) GetAllRefundsOfPayments(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// Fetch payments relations from service
	err := ctrl.Svc.GetAllRefundsForPayment(contx.Context(), payment_id, itemsPtr)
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

// Get Refunds of Payment Complement
// @Summary Get Payment to Refund Not Complement
// @Description Get Refund Payment Not Complement
// @Tags PaymentRefunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.RefundGet}
// @Param payment_id path string true "Payment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refundcomplementpayment/{payment_id} [get]
func (ctrl *BlueOmsController) GetRefundComplementPayments(contx fiber.Ctx) error {

	// validate path params
	payment_id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// Fetch payments from service
	err := ctrl.Svc.GetAllRefundspaymentDoesNotHave(contx.Context(), payment_id, itemsPtr)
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
