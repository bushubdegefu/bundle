import { api } from "./client";

export const orderService = {
  // Get a paginated list of orders
  getOrders: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_oms/order", params);
  },

  // Get a specific order by ID
  getOrderById: (orderId) => {
    return api.get(`/blue_oms/order/${orderId}`);
  },

  // Create a new order
  createOrder: (orderData) => {
    return api.post("/blue_oms/order", orderData);
  },

  // Update a order
  updateOrder: (data) => {
    return api.patch(`/blue_oms/order/${data?.orderId}`, data?.orderData);
  },

  // Delete a order
  deleteOrder: (orderId) => {
    return api.delete(`/blue_oms/order/${orderId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getOrderOrderItem: (data)=>{
		return api.get(`/blue_oms/orderorderitem/${data?.orderId}`,{ page: data?.page, size: data?.size });
	},

	// Get orderitems that can be assigned to a orderitem
	getAvailableOrderItemsForOrder: (orderId) => {
	    return api.get(`/blue_oms/orderitemcomplementorder/${orderId}`);
	},
	// Get permissions that can be assigned to a orderitem
	getAttachedOrderItemsForOrder: (orderId) => {
	    return api.get(`/blue_oms/orderitemnoncomplementorder/${orderId}`);
	},

	addOrderItemOrder: (data) => {
		return api.post(`/blue_oms/orderorderitem/${data?.orderitemId}/${data?.orderId}`);
	},

	deleteOrderItemOrder: (data) => {
		return api.delete(`/blue_oms/orderorderitem/${data?.orderitemId}/${data?.orderId}`);
	},
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getOrderPayment: (data)=>{
		return api.get(`/blue_oms/orderpayment/${data?.orderId}`,{ page: data?.page, size: data?.size });
	},

	// Get payments that can be assigned to a payment
	getAvailablePaymentsForOrder: (orderId) => {
	    return api.get(`/blue_oms/paymentcomplementorder/${orderId}`);
	},
	// Get permissions that can be assigned to a payment
	getAttachedPaymentsForOrder: (orderId) => {
	    return api.get(`/blue_oms/paymentnoncomplementorder/${orderId}`);
	},

	addPaymentOrder: (data) => {
		return api.post(`/blue_oms/orderpayment/${data?.paymentId}/${data?.orderId}`);
	},

	deletePaymentOrder: (data) => {
		return api.delete(`/blue_oms/orderpayment/${data?.paymentId}/${data?.orderId}`);
	},
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getOrderShipment: (data)=>{
		return api.get(`/blue_oms/ordershipment/${data?.orderId}`,{ page: data?.page, size: data?.size });
	},

	// Get shipments that can be assigned to a shipment
	getAvailableShipmentsForOrder: (orderId) => {
	    return api.get(`/blue_oms/shipmentcomplementorder/${orderId}`);
	},
	// Get permissions that can be assigned to a shipment
	getAttachedShipmentsForOrder: (orderId) => {
	    return api.get(`/blue_oms/shipmentnoncomplementorder/${orderId}`);
	},

	addShipmentOrder: (data) => {
		return api.post(`/blue_oms/ordershipment/${data?.shipmentId}/${data?.orderId}`);
	},

	deleteShipmentOrder: (data) => {
		return api.delete(`/blue_oms/ordershipment/${data?.shipmentId}/${data?.orderId}`);
	},
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getOrderRefund: (data)=>{
		return api.get(`/blue_oms/orderrefund/${data?.orderId}`,{ page: data?.page, size: data?.size });
	},

	// Get refunds that can be assigned to a refund
	getAvailableRefundsForOrder: (orderId) => {
	    return api.get(`/blue_oms/refundcomplementorder/${orderId}`);
	},
	// Get permissions that can be assigned to a refund
	getAttachedRefundsForOrder: (orderId) => {
	    return api.get(`/blue_oms/refundnoncomplementorder/${orderId}`);
	},

	addRefundOrder: (data) => {
		return api.post(`/blue_oms/orderrefund/${data?.refundId}/${data?.orderId}`);
	},

	deleteRefundOrder: (data) => {
		return api.delete(`/blue_oms/orderrefund/${data?.refundId}/${data?.orderId}`);
	},

}