package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	invoicelineSearchFields = []string{}
)

// GetInvoiceLines function to get a InvoiceLines with pagination and searchFields
// @Summary Get InvoiceLines
// @Description Get InvoiceLines
// @Tags InvoiceLines
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[[]models.InvoiceLineGet]{data=[]models.InvoiceLineGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoiceline [get]
func (ctrl *BlueErpController) GetInvoiceLines(contx fiber.Ctx) error {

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

	for _, field := range invoicelineSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, invoicelineSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoiceLinesPool.Get()
	defer models.InvoiceLinesPool.Put(itemsPtr)

	// Fetch invoicelines from service
	totalCount, err := ctrl.Svc.GetInvoiceLines(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetInvoiceLineByID is a function to get a InvoiceLines by ID
// @Summary Get InvoiceLine by ID
// @Description Get invoiceline by ID
// @Tags InvoiceLines
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoiceline_id path string true "InvoiceLine ID"
// @Success 200 {object} common.ResponseHTTP[models.InvoiceLineGet]{data=models.InvoiceLineGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoiceline/{invoiceline_id} [get]
func (ctrl *BlueErpController) GetInvoiceLineByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("invoiceline_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.InvoiceLine

	// Fetch invoiceline from service
	err := ctrl.Svc.GetOneInvoiceLine(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoiceLineGetItemPool.Get()
	defer models.InvoiceLineGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add InvoiceLine to data
// @Summary Add a new InvoiceLine
// @Description Add InvoiceLine
// @Tags InvoiceLines
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoiceline body models.InvoiceLinePost true "Add InvoiceLine"
// @Success 200 {object} common.ResponseHTTP[models.InvoiceLinePost]{data=models.InvoiceLinePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoiceline [post]
func (ctrl *BlueErpController) PostInvoiceLine(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_invoiceline := models.InvoiceLinePostItemPool.Get()
	defer models.InvoiceLinePostItemPool.Put(posted_invoiceline)
	posted_invoiceline.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_invoiceline); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_invoiceline); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoiceLinePool.Get()
	defer models.InvoiceLinePool.Put(poolItem)

	// post invoiceline from service
	err := ctrl.Svc.CreateInvoiceLine(contx.Context(), posted_invoiceline, poolItem)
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

// Patch InvoiceLine to data
// @Summary Patch InvoiceLine
// @Description Patch InvoiceLine
// @Tags InvoiceLines
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoiceline body models.InvoiceLinePatch true "Patch InvoiceLine"
// @Param invoiceline_id path string true "InvoiceLine ID"
// @Success 200 {object} common.ResponseHTTP[models.InvoiceLineGet]{data=models.InvoiceLinePatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoiceline/{invoiceline_id} [patch]
func (ctrl *BlueErpController) PatchInvoiceLine(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_invoiceline := models.InvoiceLinePatchItemPool.Get()
	defer models.InvoiceLinePatchItemPool.Put(patch_invoiceline)
	patch_invoiceline.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("invoiceline_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_invoiceline); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_invoiceline); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoiceLinePool.Get()
	defer models.InvoiceLinePool.Put(poolItem)

	// patch invoiceline from service
	err := ctrl.Svc.UpdateInvoiceLine(contx.Context(), patch_invoiceline, id, poolItem)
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

// DeleteInvoiceLines function removes a invoiceline by ID
// @Summary Remove InvoiceLine by ID
// @Description Remove invoiceline by ID
// @Tags InvoiceLines
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoiceline_id path string true "InvoiceLine ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoiceline/{invoiceline_id} [delete]
func (ctrl *BlueErpController) DeleteInvoiceLine(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("invoiceline_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete invoiceline from service
	err := ctrl.Svc.DeleteInvoiceLine(contx.Context(), id)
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
