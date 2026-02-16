package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	paymentSearchFields = []string{"order_id", "provider", "status"}
)

// GetPayments function to get a Payments with pagination and searchFields
// @Summary Get Payments
// @Description Get Payments
// @Tags Payments
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param order_id query string false "Search by order_id optional field string"
// @Param provider query string false "Search by provider optional field string"
// @Param status query string false "Search by status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.PaymentGet]{data=[]models.PaymentGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/payment [get]
func (ctrl *BlueOmsController) GetPayments(contx fiber.Ctx) error {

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

	for _, field := range paymentSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, paymentSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.PaymentsPool.Get()
	defer models.PaymentsPool.Put(itemsPtr)

	// Fetch payments from service
	totalCount, err := ctrl.Svc.GetPayments(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetPaymentByID is a function to get a Payments by ID
// @Summary Get Payment by ID
// @Description Get payment by ID
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} common.ResponseHTTP[models.PaymentGet]{data=models.PaymentGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/payment/{payment_id} [get]
func (ctrl *BlueOmsController) GetPaymentByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Payment

	// Fetch payment from service
	err := ctrl.Svc.GetOnePayment(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.PaymentGetItemPool.Get()
	defer models.PaymentGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Payment to data
// @Summary Add a new Payment
// @Description Add Payment
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment body models.PaymentPost true "Add Payment"
// @Success 200 {object} common.ResponseHTTP[models.PaymentPost]{data=models.PaymentPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/payment [post]
func (ctrl *BlueOmsController) PostPayment(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_payment := models.PaymentPostItemPool.Get()
	defer models.PaymentPostItemPool.Put(posted_payment)
	posted_payment.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_payment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_payment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.PaymentPool.Get()
	defer models.PaymentPool.Put(poolItem)

	// post payment from service
	err := ctrl.Svc.CreatePayment(contx.Context(), posted_payment, poolItem)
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

// Patch Payment to data
// @Summary Patch Payment
// @Description Patch Payment
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment body models.PaymentPatch true "Patch Payment"
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} common.ResponseHTTP[models.PaymentGet]{data=models.PaymentPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/payment/{payment_id} [patch]
func (ctrl *BlueOmsController) PatchPayment(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_payment := models.PaymentPatchItemPool.Get()
	defer models.PaymentPatchItemPool.Put(patch_payment)
	patch_payment.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("payment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_payment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_payment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.PaymentPool.Get()
	defer models.PaymentPool.Put(poolItem)

	// patch payment from service
	err := ctrl.Svc.UpdatePayment(contx.Context(), patch_payment, id, poolItem)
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

// DeletePayments function removes a payment by ID
// @Summary Remove Payment by ID
// @Description Remove payment by ID
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payment_id path string true "Payment ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/payment/{payment_id} [delete]
func (ctrl *BlueOmsController) DeletePayment(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("payment_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete payment from service
	err := ctrl.Svc.DeletePayment(contx.Context(), id)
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
