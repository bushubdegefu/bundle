package blue_erp

//	@title			Swagger blue-erp API
//	@version		0.1
//	@description	This is blue-erp API OPENAPI Documentation.
//	@termsOfService	http://swagger.io/terms/
//  @BasePath  /api/v1

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						X-APP-TOKEN
//	@description				Description for what is this security definition being used

//	@securityDefinitions.apikey Refresh
//	@in							header
//	@name						X-REFRESH-TOKEN
//	@description				Description for what is this security definition being used

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/controllers"
	"github.com/gofiber/fiber/v3"
)

// Please Note the sequence you mount the middlewares
func SetupRoutes(app *fiber.App, ctrls *controllers.BlueErpController) {

	// then authentication middlware
	gapp := app.Group("/api/v1/blue_erp")

	gapp.Get("/customer", ctrls.GetCustomers).Name("blue_erp_can_view_customer")
	gapp.Get("/customer/:customer_id", ctrls.GetCustomerByID).Name("blue_erp_can_view_customer")
	gapp.Post("/customer", ctrls.PostCustomer).Name("blue_erp_can_add_customer")
	gapp.Patch("/customer/:customer_id", ctrls.PatchCustomer).Name("blue_erp_can_change_customer")
	gapp.Delete("/customer/:customer_id", ctrls.DeleteCustomer).Name("blue_erp_can_delete_customer")

	gapp.Post("/customerinvoice/:invoice_id/:customer_id", ctrls.AddInvoiceToCustomer).Name("blue_erp_can_add_invoice")
	gapp.Delete("/customerinvoice/:invoice_id/:customer_id", ctrls.DeleteInvoiceFromCustomer).Name("blue_erp_can_delete_invoice")
	gapp.Get("/customerinvoice/:customer_id", ctrls.GetInvoicesOfCustomers).Name("blue_erp_can_view_invoice")
	gapp.Get("/invoicenoncomplementcustomer/:customer_id", ctrls.GetAllInvoicesOfCustomers).Name("blue_erp_can_view_invoicecomplement")
	gapp.Get("/invoicecomplementcustomer/:customer_id", ctrls.GetInvoiceComplementCustomers).Name("blue_erp_can_view_invoicecomplement")

	gapp.Get("/invoice", ctrls.GetInvoices).Name("blue_erp_can_view_invoice")
	gapp.Get("/invoice/:invoice_id", ctrls.GetInvoiceByID).Name("blue_erp_can_view_invoice")
	gapp.Post("/invoice", ctrls.PostInvoice).Name("blue_erp_can_add_invoice")
	gapp.Patch("/invoice/:invoice_id", ctrls.PatchInvoice).Name("blue_erp_can_change_invoice")
	gapp.Delete("/invoice/:invoice_id", ctrls.DeleteInvoice).Name("blue_erp_can_delete_invoice")

	gapp.Post("/invoiceinvoiceline/:invoiceline_id/:invoice_id", ctrls.AddInvoiceLineToInvoice).Name("blue_erp_can_add_invoiceline")
	gapp.Delete("/invoiceinvoiceline/:invoiceline_id/:invoice_id", ctrls.DeleteInvoiceLineFromInvoice).Name("blue_erp_can_delete_invoiceline")
	gapp.Get("/invoiceinvoiceline/:invoice_id", ctrls.GetInvoiceLinesOfInvoices).Name("blue_erp_can_view_invoiceline")
	gapp.Get("/invoicelinenoncomplementinvoice/:invoice_id", ctrls.GetAllInvoiceLinesOfInvoices).Name("blue_erp_can_view_invoicelinecomplement")
	gapp.Get("/invoicelinecomplementinvoice/:invoice_id", ctrls.GetInvoiceLineComplementInvoices).Name("blue_erp_can_view_invoicelinecomplement")

	gapp.Post("/invoicejournalentry/:journalentry_id/:invoice_id", ctrls.AddJournalEntryToInvoice).Name("blue_erp_can_add_journalentry")
	gapp.Delete("/invoicejournalentry/:journalentry_id/:invoice_id", ctrls.DeleteJournalEntryFromInvoice).Name("blue_erp_can_delete_journalentry")
	gapp.Get("/invoicejournalentry/:invoice_id", ctrls.GetJournalEntrysOfInvoices).Name("blue_erp_can_view_journalentry")
	gapp.Get("/journalentrynoncomplementinvoice/:invoice_id", ctrls.GetAllJournalEntrysOfInvoices).Name("blue_erp_can_view_journalentrycomplement")
	gapp.Get("/journalentrycomplementinvoice/:invoice_id", ctrls.GetJournalEntryComplementInvoices).Name("blue_erp_can_view_journalentrycomplement")

	gapp.Get("/invoiceline", ctrls.GetInvoiceLines).Name("blue_erp_can_view_invoiceline")
	gapp.Get("/invoiceline/:invoiceline_id", ctrls.GetInvoiceLineByID).Name("blue_erp_can_view_invoiceline")
	gapp.Post("/invoiceline", ctrls.PostInvoiceLine).Name("blue_erp_can_add_invoiceline")
	gapp.Patch("/invoiceline/:invoiceline_id", ctrls.PatchInvoiceLine).Name("blue_erp_can_change_invoiceline")
	gapp.Delete("/invoiceline/:invoiceline_id", ctrls.DeleteInvoiceLine).Name("blue_erp_can_delete_invoiceline")

	gapp.Get("/journalentry", ctrls.GetJournalEntrys).Name("blue_erp_can_view_journalentry")
	gapp.Get("/journalentry/:journalentry_id", ctrls.GetJournalEntryByID).Name("blue_erp_can_view_journalentry")
	gapp.Post("/journalentry", ctrls.PostJournalEntry).Name("blue_erp_can_add_journalentry")
	gapp.Patch("/journalentry/:journalentry_id", ctrls.PatchJournalEntry).Name("blue_erp_can_change_journalentry")
	gapp.Delete("/journalentry/:journalentry_id", ctrls.DeleteJournalEntry).Name("blue_erp_can_delete_journalentry")

	gapp.Post("/journalentryledgerentry/:ledgerentry_id/:journalentry_id", ctrls.AddLedgerEntryToJournalEntry).Name("blue_erp_can_add_ledgerentry")
	gapp.Delete("/journalentryledgerentry/:ledgerentry_id/:journalentry_id", ctrls.DeleteLedgerEntryFromJournalEntry).Name("blue_erp_can_delete_ledgerentry")
	gapp.Get("/journalentryledgerentry/:journalentry_id", ctrls.GetLedgerEntrysOfJournalEntrys).Name("blue_erp_can_view_ledgerentry")
	gapp.Get("/ledgerentrynoncomplementjournalentry/:journalentry_id", ctrls.GetAllLedgerEntrysOfJournalEntrys).Name("blue_erp_can_view_ledgerentrycomplement")
	gapp.Get("/ledgerentrycomplementjournalentry/:journalentry_id", ctrls.GetLedgerEntryComplementJournalEntrys).Name("blue_erp_can_view_ledgerentrycomplement")

	gapp.Post("/journalentryinvoice/:invoice_id/:journalentry_id", ctrls.AddInvoiceToJournalEntry).Name("blue_erp_can_add_invoice")
	gapp.Delete("/journalentryinvoice/:invoice_id/:journalentry_id", ctrls.DeleteInvoiceFromJournalEntry).Name("blue_erp_can_delete_invoice")
	gapp.Get("/journalentryinvoice/:journalentry_id", ctrls.GetInvoicesOfJournalEntrys).Name("blue_erp_can_view_invoice")
	gapp.Get("/invoicenoncomplementjournalentry/:journalentry_id", ctrls.GetAllInvoicesOfJournalEntrys).Name("blue_erp_can_view_invoicecomplement")
	gapp.Get("/invoicecomplementjournalentry/:journalentry_id", ctrls.GetInvoiceComplementJournalEntrys).Name("blue_erp_can_view_invoicecomplement")

	gapp.Get("/ledgerentry", ctrls.GetLedgerEntrys).Name("blue_erp_can_view_ledgerentry")
	gapp.Get("/ledgerentry/:ledgerentry_id", ctrls.GetLedgerEntryByID).Name("blue_erp_can_view_ledgerentry")
	gapp.Post("/ledgerentry", ctrls.PostLedgerEntry).Name("blue_erp_can_add_ledgerentry")
	gapp.Patch("/ledgerentry/:ledgerentry_id", ctrls.PatchLedgerEntry).Name("blue_erp_can_change_ledgerentry")
	gapp.Delete("/ledgerentry/:ledgerentry_id", ctrls.DeleteLedgerEntry).Name("blue_erp_can_delete_ledgerentry")

	gapp.Post("/ledgerentryjournalentry/:journalentry_id/:ledgerentry_id", ctrls.AddJournalEntryToLedgerEntry).Name("blue_erp_can_add_journalentry")
	gapp.Delete("/ledgerentryjournalentry/:journalentry_id/:ledgerentry_id", ctrls.DeleteJournalEntryFromLedgerEntry).Name("blue_erp_can_delete_journalentry")
	gapp.Get("/ledgerentryjournalentry/:ledgerentry_id", ctrls.GetJournalEntrysOfLedgerEntrys).Name("blue_erp_can_view_journalentry")
	gapp.Get("/journalentrynoncomplementledgerentry/:ledgerentry_id", ctrls.GetAllJournalEntrysOfLedgerEntrys).Name("blue_erp_can_view_journalentrycomplement")
	gapp.Get("/journalentrycomplementledgerentry/:ledgerentry_id", ctrls.GetJournalEntryComplementLedgerEntrys).Name("blue_erp_can_view_journalentrycomplement")

}
