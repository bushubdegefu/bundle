import { api } from "./client";

export const invoiceService = {
  // Get a paginated list of invoices
  getInvoices: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_erp/invoice", params);
  },

  // Get a specific invoice by ID
  getInvoiceById: (invoiceId) => {
    return api.get(`/blue_erp/invoice/${invoiceId}`);
  },

  // Create a new invoice
  createInvoice: (invoiceData) => {
    return api.post("/blue_erp/invoice", invoiceData);
  },

  // Update a invoice
  updateInvoice: (data) => {
    return api.patch(`/blue_erp/invoice/${data?.invoiceId}`, data?.invoiceData);
  },

  // Delete a invoice
  deleteInvoice: (invoiceId) => {
    return api.delete(`/blue_erp/invoice/${invoiceId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getInvoiceInvoiceLine: (data)=>{
		return api.get(`/blue_erp/invoiceinvoiceline/${data?.invoiceId}`,{ page: data?.page, size: data?.size });
	},

	// Get invoicelines that can be assigned to a invoiceline
	getAvailableInvoiceLinesForInvoice: (invoiceId) => {
	    return api.get(`/blue_erp/invoicelinecomplementinvoice/${invoiceId}`);
	},
	// Get permissions that can be assigned to a invoiceline
	getAttachedInvoiceLinesForInvoice: (invoiceId) => {
	    return api.get(`/blue_erp/invoicelinenoncomplementinvoice/${invoiceId}`);
	},

	addInvoiceLineInvoice: (data) => {
		return api.post(`/blue_erp/invoiceinvoiceline/${data?.invoicelineId}/${data?.invoiceId}`);
	},

	deleteInvoiceLineInvoice: (data) => {
		return api.delete(`/blue_erp/invoiceinvoiceline/${data?.invoicelineId}/${data?.invoiceId}`);
	},
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getInvoiceJournalEntry: (data)=>{
		return api.get(`/blue_erp/invoicejournalentry/${data?.invoiceId}`,{ page: data?.page, size: data?.size });
	},

	// Get journalentrys that can be assigned to a journalentry
	getAvailableJournalEntrysForInvoice: (invoiceId) => {
	    return api.get(`/blue_erp/journalentrycomplementinvoice/${invoiceId}`);
	},
	// Get permissions that can be assigned to a journalentry
	getAttachedJournalEntrysForInvoice: (invoiceId) => {
	    return api.get(`/blue_erp/journalentrynoncomplementinvoice/${invoiceId}`);
	},

	addJournalEntryInvoice: (data) => {
		return api.post(`/blue_erp/invoicejournalentry/${data?.journalentryId}/${data?.invoiceId}`);
	},

	deleteJournalEntryInvoice: (data) => {
		return api.delete(`/blue_erp/invoicejournalentry/${data?.journalentryId}/${data?.invoiceId}`);
	},

}