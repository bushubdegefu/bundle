import { api } from "./client";

export const invoicelineService = {
  // Get a paginated list of invoicelines
  getInvoiceLines: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_erp/invoiceline", params);
  },

  // Get a specific invoiceline by ID
  getInvoiceLineById: (invoicelineId) => {
    return api.get(`/blue_erp/invoiceline/${invoicelineId}`);
  },

  // Create a new invoiceline
  createInvoiceLine: (invoicelineData) => {
    return api.post("/blue_erp/invoiceline", invoicelineData);
  },

  // Update a invoiceline
  updateInvoiceLine: (data) => {
    return api.patch(`/blue_erp/invoiceline/${data?.invoicelineId}`, data?.invoicelineData);
  },

  // Delete a invoiceline
  deleteInvoiceLine: (invoicelineId) => {
    return api.delete(`/blue_erp/invoiceline/${invoicelineId}`);
  },

}