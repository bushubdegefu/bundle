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
// Add JournalEntry to LedgerEntry
// @Summary Add LedgerEntry to JournalEntry
// @Description Add JournalEntry LedgerEntry
// @Tags LedgerEntryJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentryjournalentry/{journalentry_id}/{ledgerentry_id} [post]
func (ctrl *BlueErpController) AddJournalEntryToLedgerEntry(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddLedgerEntryToJournalEntry(contx.Context(), ledgerentry_id, journalentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added JournalEntry to  LedgerEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete JournalEntry from LedgerEntry
// @Summary Delete JournalEntry
// @Description Delete JournalEntry LedgerEntry
// @Tags LedgerEntryJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.LedgerEntryPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentryjournalentry/{journalentry_id}/{ledgerentry_id} [delete]
func (ctrl *BlueErpController) DeleteJournalEntryFromLedgerEntry(contx fiber.Ctx) error {

	// validate path params
	journalentry_id := contx.Params("journalentry_id")

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing JournalEntryFromLedgerEntry
	err := ctrl.Svc.RemoveLedgerEntryFromJournalEntry(contx.Context(), ledgerentry_id, journalentry_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing JournalEntry to  LedgerEntry."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get JournalEntrys of LedgerEntry
// @Summary Get LedgerEntry to JournalEntry
// @Description Get JournalEntry LedgerEntry
// @Tags LedgerEntryJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.JournalEntryGet}
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentryjournalentry/{ledgerentry_id} [get]
func (ctrl *BlueErpController) GetJournalEntrysOfLedgerEntrys(contx fiber.Ctx) error {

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
	ledgerentry_id := contx.Params("ledgerentry_id")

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
	totalCount, err := ctrl.Svc.GetLedgerEntryJournalEntrys(contx.Context(), ledgerentry_id, pagination, itemsPtr)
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

// Get JournalEntrys of LedgerEntry Not Complement
// @Summary Get LedgerEntry to JournalEntry Complement
// @Description Get JournalEntry LedgerEntry Complement
// @Tags LedgerEntryJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.JournalEntryGet}
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentrynoncomplementledgerentry/{ledgerentry_id} [get]
func (ctrl *BlueErpController) GetAllJournalEntrysOfLedgerEntrys(contx fiber.Ctx) error {

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// Fetch ledgerentrys relations from service
	err := ctrl.Svc.GetAllJournalEntrysForLedgerEntry(contx.Context(), ledgerentry_id, itemsPtr)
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

// Get JournalEntrys of LedgerEntry Complement
// @Summary Get LedgerEntry to JournalEntry Not Complement
// @Description Get JournalEntry LedgerEntry Not Complement
// @Tags LedgerEntryJournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.JournalEntryGet}
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentrycomplementledgerentry/{ledgerentry_id} [get]
func (ctrl *BlueErpController) GetJournalEntryComplementLedgerEntrys(contx fiber.Ctx) error {

	// validate path params
	ledgerentry_id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// Fetch ledgerentrys from service
	err := ctrl.Svc.GetAllJournalEntrysledgerentryDoesNotHave(contx.Context(), ledgerentry_id, itemsPtr)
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
