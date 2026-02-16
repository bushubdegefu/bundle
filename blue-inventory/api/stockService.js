import { api } from "./client";

export const stockService = {
  // Get a paginated list of stocks
  getStocks: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_inventory/stock", params);
  },

  // Get a specific stock by ID
  getStockById: (stockId) => {
    return api.get(`/blue_inventory/stock/${stockId}`);
  },

  // Create a new stock
  createStock: (stockData) => {
    return api.post("/blue_inventory/stock", stockData);
  },

  // Update a stock
  updateStock: (data) => {
    return api.patch(`/blue_inventory/stock/${data?.stockId}`, data?.stockData);
  },

  // Delete a stock
  deleteStock: (stockId) => {
    return api.delete(`/blue_inventory/stock/${stockId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getStockStockMovement: (data)=>{
		return api.get(`/blue_inventory/stockstockmovement/${data?.stockId}`,{ page: data?.page, size: data?.size });
	},

	// Get stockmovements that can be assigned to a stockmovement
	getAvailableStockMovementsForStock: (stockId) => {
	    return api.get(`/blue_inventory/stockmovementcomplementstock/${stockId}`);
	},
	// Get permissions that can be assigned to a stockmovement
	getAttachedStockMovementsForStock: (stockId) => {
	    return api.get(`/blue_inventory/stockmovementnoncomplementstock/${stockId}`);
	},

	addStockMovementStock: (data) => {
		return api.post(`/blue_inventory/stockstockmovement/${data?.stockmovementId}/${data?.stockId}`);
	},

	deleteStockMovementStock: (data) => {
		return api.delete(`/blue_inventory/stockstockmovement/${data?.stockmovementId}/${data?.stockId}`);
	},

}