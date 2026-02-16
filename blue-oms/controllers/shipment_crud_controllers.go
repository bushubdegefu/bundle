package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	shipmentSearchFields = []string{"order_id", "tracking_number", "status"}
)

// GetShipments function to get a Shipments with pagination and searchFields
// @Summary Get Shipments
// @Description Get Shipments
// @Tags Shipments
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param order_id query string false "Search by order_id optional field string"
// @Param tracking_number query string false "Search by tracking_number optional field string"
// @Param status query string false "Search by status optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.ShipmentGet]{data=[]models.ShipmentGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipment [get]
func (ctrl *BlueOmsController) GetShipments(contx fiber.Ctx) error {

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

	for _, field := range shipmentSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, shipmentSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ShipmentsPool.Get()
	defer models.ShipmentsPool.Put(itemsPtr)

	// Fetch shipments from service
	totalCount, err := ctrl.Svc.GetShipments(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetShipmentByID is a function to get a Shipments by ID
// @Summary Get Shipment by ID
// @Description Get shipment by ID
// @Tags Shipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment_id path string true "Shipment ID"
// @Success 200 {object} common.ResponseHTTP[models.ShipmentGet]{data=models.ShipmentGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipment/{shipment_id} [get]
func (ctrl *BlueOmsController) GetShipmentByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Shipment

	// Fetch shipment from service
	err := ctrl.Svc.GetOneShipment(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ShipmentGetItemPool.Get()
	defer models.ShipmentGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Shipment to data
// @Summary Add a new Shipment
// @Description Add Shipment
// @Tags Shipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment body models.ShipmentPost true "Add Shipment"
// @Success 200 {object} common.ResponseHTTP[models.ShipmentPost]{data=models.ShipmentPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipment [post]
func (ctrl *BlueOmsController) PostShipment(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_shipment := models.ShipmentPostItemPool.Get()
	defer models.ShipmentPostItemPool.Put(posted_shipment)
	posted_shipment.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_shipment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_shipment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ShipmentPool.Get()
	defer models.ShipmentPool.Put(poolItem)

	// post shipment from service
	err := ctrl.Svc.CreateShipment(contx.Context(), posted_shipment, poolItem)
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

// Patch Shipment to data
// @Summary Patch Shipment
// @Description Patch Shipment
// @Tags Shipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment body models.ShipmentPatch true "Patch Shipment"
// @Param shipment_id path string true "Shipment ID"
// @Success 200 {object} common.ResponseHTTP[models.ShipmentGet]{data=models.ShipmentPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipment/{shipment_id} [patch]
func (ctrl *BlueOmsController) PatchShipment(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_shipment := models.ShipmentPatchItemPool.Get()
	defer models.ShipmentPatchItemPool.Put(patch_shipment)
	patch_shipment.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_shipment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_shipment); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.ShipmentPool.Get()
	defer models.ShipmentPool.Put(poolItem)

	// patch shipment from service
	err := ctrl.Svc.UpdateShipment(contx.Context(), patch_shipment, id, poolItem)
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

// DeleteShipments function removes a shipment by ID
// @Summary Remove Shipment by ID
// @Description Remove shipment by ID
// @Tags Shipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment_id path string true "Shipment ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipment/{shipment_id} [delete]
func (ctrl *BlueOmsController) DeleteShipment(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("shipment_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete shipment from service
	err := ctrl.Svc.DeleteShipment(contx.Context(), id)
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
