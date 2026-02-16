import { api } from "./client";

export const productService = {
  // Get a paginated list of products
  getProducts: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_inventory/product", params);
  },

  // Get a specific product by ID
  getProductById: (productId) => {
    return api.get(`/blue_inventory/product/${productId}`);
  },

  // Create a new product
  createProduct: (productData) => {
    return api.post("/blue_inventory/product", productData);
  },

  // Update a product
  updateProduct: (data) => {
    return api.patch(`/blue_inventory/product/${data?.productId}`, data?.productData);
  },

  // Delete a product
  deleteProduct: (productId) => {
    return api.delete(`/blue_inventory/product/${productId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getProductStock: (data)=>{
		return api.get(`/blue_inventory/productstock/${data?.productId}`,{ page: data?.page, size: data?.size });
	},

	// Get stocks that can be assigned to a stock
	getAvailableStocksForProduct: (productId) => {
	    return api.get(`/blue_inventory/stockcomplementproduct/${productId}`);
	},
	// Get permissions that can be assigned to a stock
	getAttachedStocksForProduct: (productId) => {
	    return api.get(`/blue_inventory/stocknoncomplementproduct/${productId}`);
	},

	addStockProduct: (data) => {
		return api.post(`/blue_inventory/productstock/${data?.stockId}/${data?.productId}`);
	},

	deleteStockProduct: (data) => {
		return api.delete(`/blue_inventory/productstock/${data?.stockId}/${data?.productId}`);
	},

}