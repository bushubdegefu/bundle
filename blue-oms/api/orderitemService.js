import { api } from "./client";

export const orderitemService = {
  // Get a paginated list of orderitems
  getOrderItems: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_oms/orderitem", params);
  },

  // Get a specific orderitem by ID
  getOrderItemById: (orderitemId) => {
    return api.get(`/blue_oms/orderitem/${orderitemId}`);
  },

  // Create a new orderitem
  createOrderItem: (orderitemData) => {
    return api.post("/blue_oms/orderitem", orderitemData);
  },

  // Update a orderitem
  updateOrderItem: (data) => {
    return api.patch(`/blue_oms/orderitem/${data?.orderitemId}`, data?.orderitemData);
  },

  // Delete a orderitem
  deleteOrderItem: (orderitemId) => {
    return api.delete(`/blue_oms/orderitem/${orderitemId}`);
  },

}