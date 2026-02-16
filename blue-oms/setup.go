package blue_oms

//	@title			Swagger blue-oms API
//	@version		0.1
//	@description	This is blue-oms API OPENAPI Documentation.
//	@termsOfService	http://swagger.io/terms/
//  @BasePath  /api/v1

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						X-APP-TOKEN
//	@description				Description for what is this security definition being used

//	@securityDefinitions.apikey Refresh
//	@in							header
//	@name						X-REFRESH-TOKEN
//	@description				Description for what is this security definition being used

import (
	"github.com/bushubdegefu/blue-bundle/blue-oms/controllers"
	"github.com/gofiber/fiber/v3"
)

// Please Note the sequence you mount the middlewares
func SetupRoutes(app *fiber.App, ctrls *controllers.BlueOmsController) {

	// then authentication middlware
	gapp := app.Group("/api/v1/blue_oms")

	gapp.Get("/order", ctrls.GetOrders).Name("blue_oms_can_view_order")
	gapp.Get("/order/:order_id", ctrls.GetOrderByID).Name("blue_oms_can_view_order")
	gapp.Post("/order", ctrls.PostOrder).Name("blue_oms_can_add_order")
	gapp.Patch("/order/:order_id", ctrls.PatchOrder).Name("blue_oms_can_change_order")
	gapp.Delete("/order/:order_id", ctrls.DeleteOrder).Name("blue_oms_can_delete_order")

	gapp.Post("/orderorderitem/:orderitem_id/:order_id", ctrls.AddOrderItemToOrder).Name("blue_oms_can_add_orderitem")
	gapp.Delete("/orderorderitem/:orderitem_id/:order_id", ctrls.DeleteOrderItemFromOrder).Name("blue_oms_can_delete_orderitem")
	gapp.Get("/orderorderitem/:order_id", ctrls.GetOrderItemsOfOrders).Name("blue_oms_can_view_orderitem")
	gapp.Get("/orderitemnoncomplementorder/:order_id", ctrls.GetAllOrderItemsOfOrders).Name("blue_oms_can_view_orderitemcomplement")
	gapp.Get("/orderitemcomplementorder/:order_id", ctrls.GetOrderItemComplementOrders).Name("blue_oms_can_view_orderitemcomplement")

	gapp.Post("/orderpayment/:payment_id/:order_id", ctrls.AddPaymentToOrder).Name("blue_oms_can_add_payment")
	gapp.Delete("/orderpayment/:payment_id/:order_id", ctrls.DeletePaymentFromOrder).Name("blue_oms_can_delete_payment")
	gapp.Get("/orderpayment/:order_id", ctrls.GetPaymentsOfOrders).Name("blue_oms_can_view_payment")
	gapp.Get("/paymentnoncomplementorder/:order_id", ctrls.GetAllPaymentsOfOrders).Name("blue_oms_can_view_paymentcomplement")
	gapp.Get("/paymentcomplementorder/:order_id", ctrls.GetPaymentComplementOrders).Name("blue_oms_can_view_paymentcomplement")

	gapp.Post("/ordershipment/:shipment_id/:order_id", ctrls.AddShipmentToOrder).Name("blue_oms_can_add_shipment")
	gapp.Delete("/ordershipment/:shipment_id/:order_id", ctrls.DeleteShipmentFromOrder).Name("blue_oms_can_delete_shipment")
	gapp.Get("/ordershipment/:order_id", ctrls.GetShipmentsOfOrders).Name("blue_oms_can_view_shipment")
	gapp.Get("/shipmentnoncomplementorder/:order_id", ctrls.GetAllShipmentsOfOrders).Name("blue_oms_can_view_shipmentcomplement")
	gapp.Get("/shipmentcomplementorder/:order_id", ctrls.GetShipmentComplementOrders).Name("blue_oms_can_view_shipmentcomplement")

	gapp.Post("/orderrefund/:refund_id/:order_id", ctrls.AddRefundToOrder).Name("blue_oms_can_add_refund")
	gapp.Delete("/orderrefund/:refund_id/:order_id", ctrls.DeleteRefundFromOrder).Name("blue_oms_can_delete_refund")
	gapp.Get("/orderrefund/:order_id", ctrls.GetRefundsOfOrders).Name("blue_oms_can_view_refund")
	gapp.Get("/refundnoncomplementorder/:order_id", ctrls.GetAllRefundsOfOrders).Name("blue_oms_can_view_refundcomplement")
	gapp.Get("/refundcomplementorder/:order_id", ctrls.GetRefundComplementOrders).Name("blue_oms_can_view_refundcomplement")

	gapp.Get("/orderitem", ctrls.GetOrderItems).Name("blue_oms_can_view_orderitem")
	gapp.Get("/orderitem/:orderitem_id", ctrls.GetOrderItemByID).Name("blue_oms_can_view_orderitem")
	gapp.Post("/orderitem", ctrls.PostOrderItem).Name("blue_oms_can_add_orderitem")
	gapp.Patch("/orderitem/:orderitem_id", ctrls.PatchOrderItem).Name("blue_oms_can_change_orderitem")
	gapp.Delete("/orderitem/:orderitem_id", ctrls.DeleteOrderItem).Name("blue_oms_can_delete_orderitem")

	gapp.Post("/orderitemorder/:order_id/:orderitem_id", ctrls.AddOrderToOrderItem).Name("blue_oms_can_add_order")
	gapp.Delete("/orderitemorder/:order_id/:orderitem_id", ctrls.DeleteOrderFromOrderItem).Name("blue_oms_can_delete_order")
	gapp.Get("/orderitemorder/:orderitem_id", ctrls.GetOrdersOfOrderItems).Name("blue_oms_can_view_order")
	gapp.Get("/ordernoncomplementorderitem/:orderitem_id", ctrls.GetAllOrdersOfOrderItems).Name("blue_oms_can_view_ordercomplement")
	gapp.Get("/ordercomplementorderitem/:orderitem_id", ctrls.GetOrderComplementOrderItems).Name("blue_oms_can_view_ordercomplement")

	gapp.Get("/payment", ctrls.GetPayments).Name("blue_oms_can_view_payment")
	gapp.Get("/payment/:payment_id", ctrls.GetPaymentByID).Name("blue_oms_can_view_payment")
	gapp.Post("/payment", ctrls.PostPayment).Name("blue_oms_can_add_payment")
	gapp.Patch("/payment/:payment_id", ctrls.PatchPayment).Name("blue_oms_can_change_payment")
	gapp.Delete("/payment/:payment_id", ctrls.DeletePayment).Name("blue_oms_can_delete_payment")

	gapp.Post("/paymentorder/:order_id/:payment_id", ctrls.AddOrderToPayment).Name("blue_oms_can_add_order")
	gapp.Delete("/paymentorder/:order_id/:payment_id", ctrls.DeleteOrderFromPayment).Name("blue_oms_can_delete_order")
	gapp.Get("/paymentorder/:payment_id", ctrls.GetOrdersOfPayments).Name("blue_oms_can_view_order")
	gapp.Get("/ordernoncomplementpayment/:payment_id", ctrls.GetAllOrdersOfPayments).Name("blue_oms_can_view_ordercomplement")
	gapp.Get("/ordercomplementpayment/:payment_id", ctrls.GetOrderComplementPayments).Name("blue_oms_can_view_ordercomplement")

	gapp.Post("/paymentrefund/:refund_id/:payment_id", ctrls.AddRefundToPayment).Name("blue_oms_can_add_refund")
	gapp.Delete("/paymentrefund/:refund_id/:payment_id", ctrls.DeleteRefundFromPayment).Name("blue_oms_can_delete_refund")
	gapp.Get("/paymentrefund/:payment_id", ctrls.GetRefundsOfPayments).Name("blue_oms_can_view_refund")
	gapp.Get("/refundnoncomplementpayment/:payment_id", ctrls.GetAllRefundsOfPayments).Name("blue_oms_can_view_refundcomplement")
	gapp.Get("/refundcomplementpayment/:payment_id", ctrls.GetRefundComplementPayments).Name("blue_oms_can_view_refundcomplement")

	gapp.Get("/refund", ctrls.GetRefunds).Name("blue_oms_can_view_refund")
	gapp.Get("/refund/:refund_id", ctrls.GetRefundByID).Name("blue_oms_can_view_refund")
	gapp.Post("/refund", ctrls.PostRefund).Name("blue_oms_can_add_refund")
	gapp.Patch("/refund/:refund_id", ctrls.PatchRefund).Name("blue_oms_can_change_refund")
	gapp.Delete("/refund/:refund_id", ctrls.DeleteRefund).Name("blue_oms_can_delete_refund")

	gapp.Post("/refundorder/:order_id/:refund_id", ctrls.AddOrderToRefund).Name("blue_oms_can_add_order")
	gapp.Delete("/refundorder/:order_id/:refund_id", ctrls.DeleteOrderFromRefund).Name("blue_oms_can_delete_order")
	gapp.Get("/refundorder/:refund_id", ctrls.GetOrdersOfRefunds).Name("blue_oms_can_view_order")
	gapp.Get("/ordernoncomplementrefund/:refund_id", ctrls.GetAllOrdersOfRefunds).Name("blue_oms_can_view_ordercomplement")
	gapp.Get("/ordercomplementrefund/:refund_id", ctrls.GetOrderComplementRefunds).Name("blue_oms_can_view_ordercomplement")

	gapp.Post("/refundpayment/:payment_id/:refund_id", ctrls.AddPaymentToRefund).Name("blue_oms_can_add_payment")
	gapp.Delete("/refundpayment/:payment_id/:refund_id", ctrls.DeletePaymentFromRefund).Name("blue_oms_can_delete_payment")
	gapp.Get("/refundpayment/:refund_id", ctrls.GetPaymentsOfRefunds).Name("blue_oms_can_view_payment")
	gapp.Get("/paymentnoncomplementrefund/:refund_id", ctrls.GetAllPaymentsOfRefunds).Name("blue_oms_can_view_paymentcomplement")
	gapp.Get("/paymentcomplementrefund/:refund_id", ctrls.GetPaymentComplementRefunds).Name("blue_oms_can_view_paymentcomplement")

	gapp.Get("/shipment", ctrls.GetShipments).Name("blue_oms_can_view_shipment")
	gapp.Get("/shipment/:shipment_id", ctrls.GetShipmentByID).Name("blue_oms_can_view_shipment")
	gapp.Post("/shipment", ctrls.PostShipment).Name("blue_oms_can_add_shipment")
	gapp.Patch("/shipment/:shipment_id", ctrls.PatchShipment).Name("blue_oms_can_change_shipment")
	gapp.Delete("/shipment/:shipment_id", ctrls.DeleteShipment).Name("blue_oms_can_delete_shipment")

	gapp.Post("/shipmentorder/:order_id/:shipment_id", ctrls.AddOrderToShipment).Name("blue_oms_can_add_order")
	gapp.Delete("/shipmentorder/:order_id/:shipment_id", ctrls.DeleteOrderFromShipment).Name("blue_oms_can_delete_order")
	gapp.Get("/shipmentorder/:shipment_id", ctrls.GetOrdersOfShipments).Name("blue_oms_can_view_order")
	gapp.Get("/ordernoncomplementshipment/:shipment_id", ctrls.GetAllOrdersOfShipments).Name("blue_oms_can_view_ordercomplement")
	gapp.Get("/ordercomplementshipment/:shipment_id", ctrls.GetOrderComplementShipments).Name("blue_oms_can_view_ordercomplement")

}
