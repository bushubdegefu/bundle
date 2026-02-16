import { api } from "./client";

export const stockmovementService = {
  // Get a paginated list of stockmovements
  getStockMovements: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_inventory/stockmovement", params);
  },

  // Get a specific stockmovement by ID
  getStockMovementById: (stockmovementId) => {
    return api.get(`/blue_inventory/stockmovement/${stockmovementId}`);
  },

  // Create a new stockmovement
  createStockMovement: (stockmovementData) => {
    return api.post("/blue_inventory/stockmovement", stockmovementData);
  },

  // Update a stockmovement
  updateStockMovement: (data) => {
    return api.patch(`/blue_inventory/stockmovement/${data?.stockmovementId}`, data?.stockmovementData);
  },

  // Delete a stockmovement
  deleteStockMovement: (stockmovementId) => {
    return api.delete(`/blue_inventory/stockmovement/${stockmovementId}`);
  },

}