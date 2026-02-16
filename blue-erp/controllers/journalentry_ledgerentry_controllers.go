package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to LedgerEntry
// ##########################################################
// Add LedgerEntry to JournalEntry
// @Summary Add JournalEntry to LedgerEntry
// @Description Add LedgerEntry JournalEntry
// @Tags JournalEntryLedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryledgerentry/{ledgerentry_id}/{journalentry_id} [post]
func (ctrl *BlueErpController) AddLedgerEntryToJournalEntry(contx fiber.Ctx) error {

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddJournalEntryToLedgerEntry(contx.Context(), journalentry_id, ledgerentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added LedgerEntry to  JournalEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete LedgerEntry from JournalEntry
// @Summary Delete LedgerEntry
// @Description Delete LedgerEntry JournalEntry
// @Tags JournalEntryLedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Param journalentry_id path string true "JournalEntry ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.JournalEntryPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryledgerentry/{ledgerentry_id}/{journalentry_id} [delete]
func (ctrl *BlueErpController) DeleteLedgerEntryFromJournalEntry(contx fiber.Ctx) error {

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing LedgerEntryFromJournalEntry
	err := ctrl.Svc.RemoveJournalEntryFromLedgerEntry(contx.Context(), journalentry_id, ledgerentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing LedgerEntry to  JournalEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get LedgerEntrys of JournalEntry
// @Summary Get JournalEntry to LedgerEntry
// @Description Get LedgerEntry JournalEntry
// @Tags JournalEntryLedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.LedgerEntryGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentryledgerentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetLedgerEntrysOfJournalEntrys(contx fiber.Ctx) error {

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
	itemsPtr := models.LedgerEntrysPool.Get()
	defer models.LedgerEntrysPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetJournalEntryLedgerEntrys(contx.Context(), journalentry_id, pagination, itemsPtr)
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

// Get LedgerEntrys of JournalEntry Not Complement
// @Summary Get JournalEntry to LedgerEntry Complement
// @Description Get LedgerEntry JournalEntry Complement
// @Tags JournalEntryLedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.LedgerEntryGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentrynoncomplementjournalentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetAllLedgerEntrysOfJournalEntrys(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.LedgerEntrysPool.Get()
	defer models.LedgerEntrysPool.Put(itemsPtr)

	// Fetch journalentrys relations from service
	err := ctrl.Svc.GetAllLedgerEntrysForJournalEntry(contx.Context(), journalentry_id, itemsPtr)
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

// Get LedgerEntrys of JournalEntry Complement
// @Summary Get JournalEntry to LedgerEntry Not Complement
// @Description Get LedgerEntry JournalEntry Not Complement
// @Tags JournalEntryLedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.LedgerEntryGet}
// @Param journalentry_id path string true "JournalEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentrycomplementjournalentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetLedgerEntryComplementJournalEntrys(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.LedgerEntrysPool.Get()
	defer models.LedgerEntrysPool.Put(itemsPtr)

	// Fetch journalentrys from service
	err := ctrl.Svc.GetAllLedgerEntrysjournalentryDoesNotHave(contx.Context(), journalentry_id, itemsPtr)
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
