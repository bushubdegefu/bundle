package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	journalentrySearchFields = []string{"reference_number", "status"}
)

// GetJournalEntrys function to get a JournalEntrys with pagination and searchFields
// @Summary Get JournalEntrys
// @Description Get JournalEntrys
// @Tags JournalEntrys
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param reference_number query string false "Search by reference_number optional field string"
// @Param status query string false "Search by status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.JournalEntryGet]{data=[]models.JournalEntryGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentry [get]
func (ctrl *BlueErpController) GetJournalEntrys(contx fiber.Ctx) error {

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

	for _, field := range journalentrySearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, journalentrySearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JournalEntrysPool.Get()
	defer models.JournalEntrysPool.Put(itemsPtr)

	// Fetch journalentrys from service
	totalCount, err := ctrl.Svc.GetJournalEntrys(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetJournalEntryByID is a function to get a JournalEntrys by ID
// @Summary Get JournalEntry by ID
// @Description Get journalentry by ID
// @Tags JournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Success 200 {object} common.ResponseHTTP[models.JournalEntryGet]{data=models.JournalEntryGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentry/{journalentry_id} [get]
func (ctrl *BlueErpController) GetJournalEntryByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.JournalEntry

	// Fetch journalentry from service
	err := ctrl.Svc.GetOneJournalEntry(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JournalEntryGetItemPool.Get()
	defer models.JournalEntryGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add JournalEntry to data
// @Summary Add a new JournalEntry
// @Description Add JournalEntry
// @Tags JournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry body models.JournalEntryPost true "Add JournalEntry"
// @Success 200 {object} common.ResponseHTTP[models.JournalEntryPost]{data=models.JournalEntryPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentry [post]
func (ctrl *BlueErpController) PostJournalEntry(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_journalentry := models.JournalEntryPostItemPool.Get()
	defer models.JournalEntryPostItemPool.Put(posted_journalentry)
	posted_journalentry.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_journalentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_journalentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JournalEntryPool.Get()
	defer models.JournalEntryPool.Put(poolItem)

	// post journalentry from service
	err := ctrl.Svc.CreateJournalEntry(contx.Context(), posted_journalentry, poolItem)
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

// Patch JournalEntry to data
// @Summary Patch JournalEntry
// @Description Patch JournalEntry
// @Tags JournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry body models.JournalEntryPatch true "Patch JournalEntry"
// @Param journalentry_id path string true "JournalEntry ID"
// @Success 200 {object} common.ResponseHTTP[models.JournalEntryGet]{data=models.JournalEntryPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentry/{journalentry_id} [patch]
func (ctrl *BlueErpController) PatchJournalEntry(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_journalentry := models.JournalEntryPatchItemPool.Get()
	defer models.JournalEntryPatchItemPool.Put(patch_journalentry)
	patch_journalentry.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("journalentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_journalentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_journalentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JournalEntryPool.Get()
	defer models.JournalEntryPool.Put(poolItem)

	// patch journalentry from service
	err := ctrl.Svc.UpdateJournalEntry(contx.Context(), patch_journalentry, id, poolItem)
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

// DeleteJournalEntrys function removes a journalentry by ID
// @Summary Remove JournalEntry by ID
// @Description Remove journalentry by ID
// @Tags JournalEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param journalentry_id path string true "JournalEntry ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/journalentry/{journalentry_id} [delete]
func (ctrl *BlueErpController) DeleteJournalEntry(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("journalentry_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete journalentry from service
	err := ctrl.Svc.DeleteJournalEntry(contx.Context(), id)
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
