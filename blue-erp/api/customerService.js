import { api } from "./client";

export const customerService = {
  // Get a paginated list of customers
  getCustomers: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_erp/customer", params);
  },

  // Get a specific customer by ID
  getCustomerById: (customerId) => {
    return api.get(`/blue_erp/customer/${customerId}`);
  },

  // Create a new customer
  createCustomer: (customerData) => {
    return api.post("/blue_erp/customer", customerData);
  },

  // Update a customer
  updateCustomer: (data) => {
    return api.patch(`/blue_erp/customer/${data?.customerId}`, data?.customerData);
  },

  // Delete a customer
  deleteCustomer: (customerId) => {
    return api.delete(`/blue_erp/customer/${customerId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getCustomerInvoice: (data)=>{
		return api.get(`/blue_erp/customerinvoice/${data?.customerId}`,{ page: data?.page, size: data?.size });
	},

	// Get invoices that can be assigned to a invoice
	getAvailableInvoicesForCustomer: (customerId) => {
	    return api.get(`/blue_erp/invoicecomplementcustomer/${customerId}`);
	},
	// Get permissions that can be assigned to a invoice
	getAttachedInvoicesForCustomer: (customerId) => {
	    return api.get(`/blue_erp/invoicenoncomplementcustomer/${customerId}`);
	},

	addInvoiceCustomer: (data) => {
		return api.post(`/blue_erp/customerinvoice/${data?.invoiceId}/${data?.customerId}`);
	},

	deleteInvoiceCustomer: (data) => {
		return api.delete(`/blue_erp/customerinvoice/${data?.invoiceId}/${data?.customerId}`);
	},

}