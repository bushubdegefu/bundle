import { api } from "./client";

export const ledgerentryService = {
  // Get a paginated list of ledgerentrys
  getLedgerEntrys: (params = {}) => {
    const { page = 1, size = 10 } = params;
    return api.get("/blue_erp/ledgerentry", params);
  },

  // Get a specific ledgerentry by ID
  getLedgerEntryById: (ledgerentryId) => {
    return api.get(`/blue_erp/ledgerentry/${ledgerentryId}`);
  },

  // Create a new ledgerentry
  createLedgerEntry: (ledgerentryData) => {
    return api.post("/blue_erp/ledgerentry", ledgerentryData);
  },

  // Update a ledgerentry
  updateLedgerEntry: (data) => {
    return api.patch(`/blue_erp/ledgerentry/${data?.ledgerentryId}`, data?.ledgerentryData);
  },

  // Delete a ledgerentry
  deleteLedgerEntry: (ledgerentryId) => {
    return api.delete(`/blue_erp/ledgerentry/${ledgerentryId}`);
  },

}