package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Shipment
// ##########################################################
// Add Shipment to Order
// @Summary Add Order to Shipment
// @Description Add Shipment Order
// @Tags OrderShipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment_id path string true "Shipment ID"
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordershipment/{shipment_id}/{order_id} [post]
func (ctrl *BlueOmsController) AddShipmentToOrder(contx fiber.Ctx) error {

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddOrderToShipment(contx.Context(), order_id, shipment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Shipment to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Shipment from Order
// @Summary Delete Shipment
// @Description Delete Shipment Order
// @Tags OrderShipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param shipment_id path string true "Shipment ID"
// @Param order_id path string true "Order ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.OrderPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordershipment/{shipment_id}/{order_id} [delete]
func (ctrl *BlueOmsController) DeleteShipmentFromOrder(contx fiber.Ctx) error {

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing ShipmentFromOrder
	err := ctrl.Svc.RemoveOrderFromShipment(contx.Context(), order_id, shipment_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Shipment to  Order."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Shipments of Order
// @Summary Get Order to Shipment
// @Description Get Shipment Order
// @Tags OrderShipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.ShipmentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordershipment/{order_id} [get]
func (ctrl *BlueOmsController) GetShipmentsOfOrders(contx fiber.Ctx) error {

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
	order_id := contx.Params("order_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ShipmentsPool.Get()
	defer models.ShipmentsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetOrderShipments(contx.Context(), order_id, pagination, itemsPtr)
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

// Get Shipments of Order Not Complement
// @Summary Get Order to Shipment Complement
// @Description Get Shipment Order Complement
// @Tags OrderShipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ShipmentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipmentnoncomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetAllShipmentsOfOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ShipmentsPool.Get()
	defer models.ShipmentsPool.Put(itemsPtr)

	// Fetch orders relations from service
	err := ctrl.Svc.GetAllShipmentsForOrder(contx.Context(), order_id, itemsPtr)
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

// Get Shipments of Order Complement
// @Summary Get Order to Shipment Not Complement
// @Description Get Shipment Order Not Complement
// @Tags OrderShipments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.ShipmentGet}
// @Param order_id path string true "Order ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipmentcomplementorder/{order_id} [get]
func (ctrl *BlueOmsController) GetShipmentComplementOrders(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.ShipmentsPool.Get()
	defer models.ShipmentsPool.Put(itemsPtr)

	// Fetch orders from service
	err := ctrl.Svc.GetAllShipmentsorderDoesNotHave(contx.Context(), order_id, itemsPtr)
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
