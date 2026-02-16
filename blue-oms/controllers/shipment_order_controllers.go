package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Order
// ##########################################################
// Add Order to Shipment
// @Summary Add Shipment to Order
// @Description Add Order Shipment
// @Tags ShipmentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param shipment_id path string true "Shipment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipmentorder/{order_id}/{shipment_id} [post]
func (ctrl *BlueOmsController) AddOrderToShipment(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddShipmentToOrder(contx.Context(), shipment_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Order to  Shipment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Order from Shipment
// @Summary Delete Order
// @Description Delete Order Shipment
// @Tags ShipmentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param order_id path string true "Order ID"
// @Param shipment_id path string true "Shipment ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.ShipmentPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipmentorder/{order_id}/{shipment_id} [delete]
func (ctrl *BlueOmsController) DeleteOrderFromShipment(contx fiber.Ctx) error {

	// validate path params
	order_id := contx.Params("order_id")

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing OrderFromShipment
	err := ctrl.Svc.RemoveShipmentFromOrder(contx.Context(), shipment_id, order_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Order to  Shipment."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Orders of Shipment
// @Summary Get Shipment to Order
// @Description Get Order Shipment
// @Tags ShipmentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.OrderGet}
// @Param shipment_id path string true "Shipment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/shipmentorder/{shipment_id} [get]
func (ctrl *BlueOmsController) GetOrdersOfShipments(contx fiber.Ctx) error {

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
	shipment_id := contx.Params("shipment_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetShipmentOrders(contx.Context(), shipment_id, pagination, itemsPtr)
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

// Get Orders of Shipment Not Complement
// @Summary Get Shipment to Order Complement
// @Description Get Order Shipment Complement
// @Tags ShipmentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param shipment_id path string true "Shipment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordernoncomplementshipment/{shipment_id} [get]
func (ctrl *BlueOmsController) GetAllOrdersOfShipments(contx fiber.Ctx) error {

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch shipments relations from service
	err := ctrl.Svc.GetAllOrdersForShipment(contx.Context(), shipment_id, itemsPtr)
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

// Get Orders of Shipment Complement
// @Summary Get Shipment to Order Not Complement
// @Description Get Order Shipment Not Complement
// @Tags ShipmentOrders
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.OrderGet}
// @Param shipment_id path string true "Shipment ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_oms/ordercomplementshipment/{shipment_id} [get]
func (ctrl *BlueOmsController) GetOrderComplementShipments(contx fiber.Ctx) error {

	// validate path params
	shipment_id := contx.Params("shipment_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.OrdersPool.Get()
	defer models.OrdersPool.Put(itemsPtr)

	// Fetch shipments from service
	err := ctrl.Svc.GetAllOrdersshipmentDoesNotHave(contx.Context(), shipment_id, itemsPtr)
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
