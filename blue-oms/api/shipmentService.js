import { api } from "./client";

export const shipmentService = {
  // Get a paginated list of shipments
  getShipments: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_oms/shipment", params);
  },

  // Get a specific shipment by ID
  getShipmentById: (shipmentId) => {
    return api.get(`/blue_oms/shipment/${shipmentId}`);
  },

  // Create a new shipment
  createShipment: (shipmentData) => {
    return api.post("/blue_oms/shipment", shipmentData);
  },

  // Update a shipment
  updateShipment: (data) => {
    return api.patch(`/blue_oms/shipment/${data?.shipmentId}`, data?.shipmentData);
  },

  // Delete a shipment
  deleteShipment: (shipmentId) => {
    return api.delete(`/blue_oms/shipment/${shipmentId}`);
  },

}