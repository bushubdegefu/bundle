package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	invoiceSearchFields = []string{"invoice_number", "status"}
)

// GetInvoices function to get a Invoices with pagination and searchFields
// @Summary Get Invoices
// @Description Get Invoices
// @Tags Invoices
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param invoice_number query string false "Search by invoice_number optional field string"
// @Param status query string false "Search by status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.InvoiceGet]{data=[]models.InvoiceGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoice [get]
func (ctrl *BlueErpController) GetInvoices(contx fiber.Ctx) error {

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

	for _, field := range invoiceSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, invoiceSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// Fetch invoices from service
	totalCount, err := ctrl.Svc.GetInvoices(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetInvoiceByID is a function to get a Invoices by ID
// @Summary Get Invoice by ID
// @Description Get invoice by ID
// @Tags Invoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Success 200 {object} common.ResponseHTTP[models.InvoiceGet]{data=models.InvoiceGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoice/{invoice_id} [get]
func (ctrl *BlueErpController) GetInvoiceByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Invoice

	// Fetch invoice from service
	err := ctrl.Svc.GetOneInvoice(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoiceGetItemPool.Get()
	defer models.InvoiceGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Invoice to data
// @Summary Add a new Invoice
// @Description Add Invoice
// @Tags Invoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice body models.InvoicePost true "Add Invoice"
// @Success 200 {object} common.ResponseHTTP[models.InvoicePost]{data=models.InvoicePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoice [post]
func (ctrl *BlueErpController) PostInvoice(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_invoice := models.InvoicePostItemPool.Get()
	defer models.InvoicePostItemPool.Put(posted_invoice)
	posted_invoice.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_invoice); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_invoice); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoicePool.Get()
	defer models.InvoicePool.Put(poolItem)

	// post invoice from service
	err := ctrl.Svc.CreateInvoice(contx.Context(), posted_invoice, poolItem)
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

// Patch Invoice to data
// @Summary Patch Invoice
// @Description Patch Invoice
// @Tags Invoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice body models.InvoicePatch true "Patch Invoice"
// @Param invoice_id path string true "Invoice ID"
// @Success 200 {object} common.ResponseHTTP[models.InvoiceGet]{data=models.InvoicePatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoice/{invoice_id} [patch]
func (ctrl *BlueErpController) PatchInvoice(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_invoice := models.InvoicePatchItemPool.Get()
	defer models.InvoicePatchItemPool.Put(patch_invoice)
	patch_invoice.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_invoice); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_invoice); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.InvoicePool.Get()
	defer models.InvoicePool.Put(poolItem)

	// patch invoice from service
	err := ctrl.Svc.UpdateInvoice(contx.Context(), patch_invoice, id, poolItem)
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

// DeleteInvoices function removes a invoice by ID
// @Summary Remove Invoice by ID
// @Description Remove invoice by ID
// @Tags Invoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoice/{invoice_id} [delete]
func (ctrl *BlueErpController) DeleteInvoice(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("invoice_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete invoice from service
	err := ctrl.Svc.DeleteInvoice(contx.Context(), id)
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
