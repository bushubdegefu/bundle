package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	ledgerentrySearchFields = []string{"account_code"}
)

// GetLedgerEntrys function to get a LedgerEntrys with pagination and searchFields
// @Summary Get LedgerEntrys
// @Description Get LedgerEntrys
// @Tags LedgerEntrys
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param account_code query string false "Search by account_code optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.LedgerEntryGet]{data=[]models.LedgerEntryGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentry [get]
func (ctrl *BlueErpController) GetLedgerEntrys(contx fiber.Ctx) error {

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

	for _, field := range ledgerentrySearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, ledgerentrySearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.LedgerEntrysPool.Get()
	defer models.LedgerEntrysPool.Put(itemsPtr)

	// Fetch ledgerentrys from service
	totalCount, err := ctrl.Svc.GetLedgerEntrys(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetLedgerEntryByID is a function to get a LedgerEntrys by ID
// @Summary Get LedgerEntry by ID
// @Description Get ledgerentry by ID
// @Tags LedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Success 200 {object} common.ResponseHTTP[models.LedgerEntryGet]{data=models.LedgerEntryGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentry/{ledgerentry_id} [get]
func (ctrl *BlueErpController) GetLedgerEntryByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.LedgerEntry

	// Fetch ledgerentry from service
	err := ctrl.Svc.GetOneLedgerEntry(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.LedgerEntryGetItemPool.Get()
	defer models.LedgerEntryGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add LedgerEntry to data
// @Summary Add a new LedgerEntry
// @Description Add LedgerEntry
// @Tags LedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry body models.LedgerEntryPost true "Add LedgerEntry"
// @Success 200 {object} common.ResponseHTTP[models.LedgerEntryPost]{data=models.LedgerEntryPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentry [post]
func (ctrl *BlueErpController) PostLedgerEntry(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_ledgerentry := models.LedgerEntryPostItemPool.Get()
	defer models.LedgerEntryPostItemPool.Put(posted_ledgerentry)
	posted_ledgerentry.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_ledgerentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_ledgerentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.LedgerEntryPool.Get()
	defer models.LedgerEntryPool.Put(poolItem)

	// post ledgerentry from service
	err := ctrl.Svc.CreateLedgerEntry(contx.Context(), posted_ledgerentry, poolItem)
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

// Patch LedgerEntry to data
// @Summary Patch LedgerEntry
// @Description Patch LedgerEntry
// @Tags LedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry body models.LedgerEntryPatch true "Patch LedgerEntry"
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Success 200 {object} common.ResponseHTTP[models.LedgerEntryGet]{data=models.LedgerEntryPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentry/{ledgerentry_id} [patch]
func (ctrl *BlueErpController) PatchLedgerEntry(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_ledgerentry := models.LedgerEntryPatchItemPool.Get()
	defer models.LedgerEntryPatchItemPool.Put(patch_ledgerentry)
	patch_ledgerentry.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("ledgerentry_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_ledgerentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_ledgerentry); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.LedgerEntryPool.Get()
	defer models.LedgerEntryPool.Put(poolItem)

	// patch ledgerentry from service
	err := ctrl.Svc.UpdateLedgerEntry(contx.Context(), patch_ledgerentry, id, poolItem)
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

// DeleteLedgerEntrys function removes a ledgerentry by ID
// @Summary Remove LedgerEntry by ID
// @Description Remove ledgerentry by ID
// @Tags LedgerEntrys
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param ledgerentry_id path string true "LedgerEntry ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/ledgerentry/{ledgerentry_id} [delete]
func (ctrl *BlueErpController) DeleteLedgerEntry(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("ledgerentry_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete ledgerentry from service
	err := ctrl.Svc.DeleteLedgerEntry(contx.Context(), id)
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
