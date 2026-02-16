import { api } from './client'

export const inventoryService = {
  // Warehouses
  listWarehouses: (params = {}) => api.get('/blue_inventory/warehouse', params),
  getWarehouse: (id: string|number) => api.get(`/blue_inventory/warehouse/${id}`),
  createWarehouse: (data: any) => api.post('/blue_inventory/warehouse', data),
  updateWarehouse: (id: string|number, data: any) => api.patch(`/blue_inventory/warehouse/${id}`, data),
  deleteWarehouse: (id: string|number) => api.delete(`/blue_inventory/warehouse/${id}`),

  // Products
  listProducts: (params = {}) => api.get('/blue_inventory/product', params),
  getProduct: (id: string|number) => api.get(`/blue_inventory/product/${id}`),
  createProduct: (data: any) => api.post('/blue_inventory/product', data),
  updateProduct: (id: string|number, data: any) => api.patch(`/blue_inventory/product/${id}`, data),

  // Stocks
  listStocks: (params = {}) => api.get('/blue_inventory/stock', params),
  getStock: (id: string|number) => api.get(`/blue_inventory/stock/${id}`),
  adjustStock: (id: string|number, delta: any) => api.post(`/blue_inventory/stock/${id}/adjust`, delta),

  // Stock movements
  listMovements: (params = {}) => api.get('/blue_inventory/stockmovement', params),
  getMovement: (id: string|number) => api.get(`/blue_inventory/stockmovement/${id}`),
  createMovement: (data: any) => api.post('/blue_inventory/stockmovement', data),

  // Alerts
  lowStockAlerts: (threshold = 10) => api.get('/blue_inventory/lowstock', { threshold }),

  // Cross-module hooks (placeholders)
  linkShipmentToWarehouse: (shipmentId: string|number, warehouseId: string|number) => api.post(`/cross/oms/shipment/${shipmentId}/warehouse/${warehouseId}`)
}

export default inventoryService
