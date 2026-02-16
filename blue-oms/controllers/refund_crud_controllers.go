package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	refundSearchFields = []string{"order_id", "status"}
)

// GetRefunds function to get a Refunds with pagination and searchFields
// @Summary Get Refunds
// @Description Get Refunds
// @Tags Refunds
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param order_id query string false "Search by order_id optional field string"
// @Param status query string false "Search by status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.RefundGet]{data=[]models.RefundGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refund [get]
func (ctrl *BlueOmsController) GetRefunds(contx fiber.Ctx) error {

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

	for _, field := range refundSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, refundSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.RefundsPool.Get()
	defer models.RefundsPool.Put(itemsPtr)

	// Fetch refunds from service
	totalCount, err := ctrl.Svc.GetRefunds(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetRefundByID is a function to get a Refunds by ID
// @Summary Get Refund by ID
// @Description Get refund by ID
// @Tags Refunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Success 200 {object} common.ResponseHTTP[models.RefundGet]{data=models.RefundGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refund/{refund_id} [get]
func (ctrl *BlueOmsController) GetRefundByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Refund

	// Fetch refund from service
	err := ctrl.Svc.GetOneRefund(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.RefundGetItemPool.Get()
	defer models.RefundGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Refund to data
// @Summary Add a new Refund
// @Description Add Refund
// @Tags Refunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund body models.RefundPost true "Add Refund"
// @Success 200 {object} common.ResponseHTTP[models.RefundPost]{data=models.RefundPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refund [post]
func (ctrl *BlueOmsController) PostRefund(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_refund := models.RefundPostItemPool.Get()
	defer models.RefundPostItemPool.Put(posted_refund)
	posted_refund.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_refund); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_refund); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.RefundPool.Get()
	defer models.RefundPool.Put(poolItem)

	// post refund from service
	err := ctrl.Svc.CreateRefund(contx.Context(), posted_refund, poolItem)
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

// Patch Refund to data
// @Summary Patch Refund
// @Description Patch Refund
// @Tags Refunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund body models.RefundPatch true "Patch Refund"
// @Param refund_id path string true "Refund ID"
// @Success 200 {object} common.ResponseHTTP[models.RefundGet]{data=models.RefundPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refund/{refund_id} [patch]
func (ctrl *BlueOmsController) PatchRefund(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_refund := models.RefundPatchItemPool.Get()
	defer models.RefundPatchItemPool.Put(patch_refund)
	patch_refund.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("refund_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_refund); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_refund); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.RefundPool.Get()
	defer models.RefundPool.Put(poolItem)

	// patch refund from service
	err := ctrl.Svc.UpdateRefund(contx.Context(), patch_refund, id, poolItem)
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

// DeleteRefunds function removes a refund by ID
// @Summary Remove Refund by ID
// @Description Remove refund by ID
// @Tags Refunds
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param refund_id path string true "Refund ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/refund/{refund_id} [delete]
func (ctrl *BlueOmsController) DeleteRefund(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("refund_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete refund from service
	err := ctrl.Svc.DeleteRefund(contx.Context(), id)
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
