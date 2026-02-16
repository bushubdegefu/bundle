import { api } from "./client";

export const warehouseService = {
  // Get a paginated list of warehouses
  getWarehouses: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_inventory/warehouse", params);
  },

  // Get a specific warehouse by ID
  getWarehouseById: (warehouseId) => {
    return api.get(`/blue_inventory/warehouse/${warehouseId}`);
  },

  // Create a new warehouse
  createWarehouse: (warehouseData) => {
    return api.post("/blue_inventory/warehouse", warehouseData);
  },

  // Update a warehouse
  updateWarehouse: (data) => {
    return api.patch(`/blue_inventory/warehouse/${data?.warehouseId}`, data?.warehouseData);
  },

  // Delete a warehouse
  deleteWarehouse: (warehouseId) => {
    return api.delete(`/blue_inventory/warehouse/${warehouseId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getWarehouseStock: (data)=>{
		return api.get(`/blue_inventory/warehousestock/${data?.warehouseId}`,{ page: data?.page, size: data?.size });
	},

	// Get stocks that can be assigned to a stock
	getAvailableStocksForWarehouse: (warehouseId) => {
	    return api.get(`/blue_inventory/stockcomplementwarehouse/${warehouseId}`);
	},
	// Get permissions that can be assigned to a stock
	getAttachedStocksForWarehouse: (warehouseId) => {
	    return api.get(`/blue_inventory/stocknoncomplementwarehouse/${warehouseId}`);
	},

	addStockWarehouse: (data) => {
		return api.post(`/blue_inventory/warehousestock/${data?.stockId}/${data?.warehouseId}`);
	},

	deleteStockWarehouse: (data) => {
		return api.delete(`/blue_inventory/warehousestock/${data?.stockId}/${data?.warehouseId}`);
	},

}