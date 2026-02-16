import { api } from "./client";

export const journalentryService = {
  // Get a paginated list of journalentrys
  getJournalEntrys: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_erp/journalentry", params);
  },

  // Get a specific journalentry by ID
  getJournalEntryById: (journalentryId) => {
    return api.get(`/blue_erp/journalentry/${journalentryId}`);
  },

  // Create a new journalentry
  createJournalEntry: (journalentryData) => {
    return api.post("/blue_erp/journalentry", journalentryData);
  },

  // Update a journalentry
  updateJournalEntry: (data) => {
    return api.patch(`/blue_erp/journalentry/${data?.journalentryId}`, data?.journalentryData);
  },

  // Delete a journalentry
  deleteJournalEntry: (journalentryId) => {
    return api.delete(`/blue_erp/journalentry/${journalentryId}`);
  },
//###############################################
// Now realationshipQeury Endpoints(one to Many)
//###############################################
	getJournalEntryLedgerEntry: (data)=>{
		return api.get(`/blue_erp/journalentryledgerentry/${data?.journalentryId}`,{ page: data?.page, size: data?.size });
	},

	// Get ledgerentrys that can be assigned to a ledgerentry
	getAvailableLedgerEntrysForJournalEntry: (journalentryId) => {
	    return api.get(`/blue_erp/ledgerentrycomplementjournalentry/${journalentryId}`);
	},
	// Get permissions that can be assigned to a ledgerentry
	getAttachedLedgerEntrysForJournalEntry: (journalentryId) => {
	    return api.get(`/blue_erp/ledgerentrynoncomplementjournalentry/${journalentryId}`);
	},

	addLedgerEntryJournalEntry: (data) => {
		return api.post(`/blue_erp/journalentryledgerentry/${data?.ledgerentryId}/${data?.journalentryId}`);
	},

	deleteLedgerEntryJournalEntry: (data) => {
		return api.delete(`/blue_erp/journalentryledgerentry/${data?.ledgerentryId}/${data?.journalentryId}`);
	},

}