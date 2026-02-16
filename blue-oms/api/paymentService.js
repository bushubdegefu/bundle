import { api } from "./client";

export const paymentService = {
  // Get a paginated list of payments
  getPayments: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_oms/payment", params);
  },

  // Get a specific payment by ID
  getPaymentById: (paymentId) => {
    return api.get(`/blue_oms/payment/${paymentId}`);
  },

  // Create a new payment
  createPayment: (paymentData) => {
    return api.post("/blue_oms/payment", paymentData);
  },

  // Update a payment
  updatePayment: (data) => {
    return api.patch(`/blue_oms/payment/${data?.paymentId}`, data?.paymentData);
  },

  // Delete a payment
  deletePayment: (paymentId) => {
    return api.delete(`/blue_oms/payment/${paymentId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getPaymentRefund: (data)=>{
		return api.get(`/blue_oms/paymentrefund/${data?.paymentId}`,{ page: data?.page, size: data?.size });
	},

	// Get refunds that can be assigned to a refund
	getAvailableRefundsForPayment: (paymentId) => {
	    return api.get(`/blue_oms/refundcomplementpayment/${paymentId}`);
	},
	// Get permissions that can be assigned to a refund
	getAttachedRefundsForPayment: (paymentId) => {
	    return api.get(`/blue_oms/refundnoncomplementpayment/${paymentId}`);
	},

	addRefundPayment: (data) => {
		return api.post(`/blue_oms/paymentrefund/${data?.refundId}/${data?.paymentId}`);
	},

	deleteRefundPayment: (data) => {
		return api.delete(`/blue_oms/paymentrefund/${data?.refundId}/${data?.paymentId}`);
	},

}