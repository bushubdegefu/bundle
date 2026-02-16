package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to JournalEntry
// ##########################################################
// Add JournalEntry to Invoice
// @Summary Add Invoice to JournalEntry
// @Description Add JournalEntry Invoice
// @Tags InvoiceJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Param invoice_id path string true "Invoice ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicejournalentry/{journalentry_id}/{invoice_id} [post]
func (ctrl *BlueErpController) AddJournalEntryToInvoice(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddInvoiceToJournalEntry(contx.Context(), invoice_id, journalentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added JournalEntry to  Invoice."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete JournalEntry from Invoice
// @Summary Delete JournalEntry
// @Description Delete JournalEntry Invoice
// @Tags InvoiceJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Param invoice_id path string true "Invoice ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.InvoicePost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicejournalentry/{journalentry_id}/{invoice_id} [delete]
func (ctrl *BlueErpController) DeleteJournalEntryFromInvoice(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing JournalEntryFromInvoice
	err := ctrl.Svc.RemoveInvoiceFromJournalEntry(contx.Context(), invoice_id, journalentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing JournalEntry to  Invoice."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get JournalEntrys of Invoice
// @Summary Get Invoice to JournalEntry
// @Description Get JournalEntry Invoice
// @Tags InvoiceJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.JournalEntryGet}
// @Param invoice_id path string true "Invoice ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicejournalentry/{invoice_id} [get]
func (ctrl *BlueErpController) GetJournalEntrysOfInvoices(contx fiber.Ctx) error {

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
	invoice_id := contx.Params("invoice_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetInvoiceJournalEntrys(contx.Context(), invoice_id, pagination, itemsPtr)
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

// Get JournalEntrys of Invoice Not Complement
// @Summary Get Invoice to JournalEntry Complement
// @Description Get JournalEntry Invoice Complement
// @Tags InvoiceJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.JournalEntryGet}
// @Param invoice_id path string true "Invoice ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentrynoncomplementinvoice/{invoice_id} [get]
func (ctrl *BlueErpController) GetAllJournalEntrysOfInvoices(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// Fetch invoices relations from service
	err := ctrl.Svc.GetAllJournalEntrysForInvoice(contx.Context(), invoice_id, itemsPtr)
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

// Get JournalEntrys of Invoice Complement
// @Summary Get Invoice to JournalEntry Not Complement
// @Description Get JournalEntry Invoice Not Complement
// @Tags InvoiceJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.JournalEntryGet}
// @Param invoice_id path string true "Invoice ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentrycomplementinvoice/{invoice_id} [get]
func (ctrl *BlueErpController) GetJournalEntryComplementInvoices(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// Fetch invoices from service
	err := ctrl.Svc.GetAllJournalEntrysinvoiceDoesNotHave(contx.Context(), invoice_id, itemsPtr)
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
