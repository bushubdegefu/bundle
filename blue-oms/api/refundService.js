import { api } from "./client";

export const refundService = {
  // Get a paginated list of refunds
  getRefunds: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_oms/refund", params);
  },

  // Get a specific refund by ID
  getRefundById: (refundId) => {
    return api.get(`/blue_oms/refund/${refundId}`);
  },

  // Create a new refund
  createRefund: (refundData) => {
    return api.post("/blue_oms/refund", refundData);
  },

  // Update a refund
  updateRefund: (data) => {
    return api.patch(`/blue_oms/refund/${data?.refundId}`, data?.refundData);
  },

  // Delete a refund
  deleteRefund: (refundId) => {
    return api.delete(`/blue_oms/refund/${refundId}`);
  },

}