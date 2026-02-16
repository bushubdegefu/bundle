package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Invoice
// ##########################################################
// Add Invoice to JournalEntry
// @Summary Add JournalEntry to Invoice
// @Description Add Invoice JournalEntry
// @Tags JournalEntryInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryinvoice/{invoice_id}/{journalentry_id} [post]
func (ctrl *BlueErpController) AddInvoiceToJournalEntry(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddJournalEntryToInvoice(contx.Context(), journalentry_id, invoice_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Invoice to  JournalEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Invoice from JournalEntry
// @Summary Delete Invoice
// @Description Delete Invoice JournalEntry
// @Tags JournalEntryInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Param journalentry_id path string true "JournalEntry ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.JournalEntryPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryinvoice/{invoice_id}/{journalentry_id} [delete]
func (ctrl *BlueErpController) DeleteInvoiceFromJournalEntry(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing InvoiceFromJournalEntry
	err := ctrl.Svc.RemoveJournalEntryFromInvoice(contx.Context(), journalentry_id, invoice_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Invoice to  JournalEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Invoices of JournalEntry
// @Summary Get JournalEntry to Invoice
// @Description Get Invoice JournalEntry
// @Tags JournalEntryInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.InvoiceGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryinvoice/{journalentry_id} [get]
func (ctrl *BlueErpController) GetInvoicesOfJournalEntrys(contx fiber.Ctx) error {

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
	journalentry_id := contx.Params("journalentry_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetJournalEntryInvoices(contx.Context(), journalentry_id, pagination, itemsPtr)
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

// Get Invoices of JournalEntry Not Complement
// @Summary Get JournalEntry to Invoice Complement
// @Description Get Invoice JournalEntry Complement
// @Tags JournalEntryInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.InvoiceGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicenoncomplementjournalentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetAllInvoicesOfJournalEntrys(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// Fetch journalentrys relations from service
	err := ctrl.Svc.GetAllInvoicesForJournalEntry(contx.Context(), journalentry_id, itemsPtr)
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

// Get Invoices of JournalEntry Complement
// @Summary Get JournalEntry to Invoice Not Complement
// @Description Get Invoice JournalEntry Not Complement
// @Tags JournalEntryInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.InvoiceGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicecomplementjournalentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetInvoiceComplementJournalEntrys(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// Fetch journalentrys from service
	err := ctrl.Svc.GetAllInvoicesjournalentryDoesNotHave(contx.Context(), journalentry_id, itemsPtr)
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
