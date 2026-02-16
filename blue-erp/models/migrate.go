package models

import (
	"fmt"
	"log"
	"strings"
	"time"

	blue_admin_models "github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/configs"
	"github.com/bushubdegefu/blue-bundle/database"
	"github.com/bushubdegefu/blue-bundle/logs"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

func BoolPtr(b bool) *bool {
	return &b
}

func TimePtr(b time.Time) *time.Time {
	return &b
}

func StrPtr(t time.Time) *string {
	s := t.Format(time.RFC3339) // e.g., "2026-01-27T14:45:00Z"
	return &s
}

func InitDatabase(test_flag bool, cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_erp", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection Opened to Database")

	// ✅ Enable foreign keys (only needed for SQLite)
	if cfg.Get(fmt.Sprintf("%v_DB_TYPE", strings.ToUpper("blue_erp"))) == "sqlite" {
		if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
			log.Fatalf("Failed to enable foreign keys: %v", err)
		}
		fmt.Println("Foreign keys enabled for SQLite")
	}

	if err := db.AutoMigrate(
		&Customer{},
		&Invoice{},
		&InvoiceLine{},
		&JournalEntry{},
		&LedgerEntry{},
	); err != nil {
		log.Fatalln(err)
	}
	fmt.Println("Database Migrated")

}

func CleanDatabase(test_flag bool, cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err == nil {
		fmt.Println("Connection Opened to Database")
		fmt.Println("Dropping Models if Exist")
		err := db.Migrator().DropTable(
			&Customer{},
			&Invoice{},
			&InvoiceLine{},
			&JournalEntry{},
			&LedgerEntry{},
		)
		if err != nil {
			fmt.Println("Error dropping tables:", err)
		}
		fmt.Println("Database Cleaned")
	} else {
		panic(err)
	}
}

func ResourceMigration(cfg *configs.EnvConfig, logger *logs.Logger) {

	dbbundle, err := database.ReturnSession("blue_admin", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}

	// ########################
	uuid_uuid, _ := uuid.NewV7()
	apps := []blue_admin_models.App{
		{
			Name:        "blue-erp",
			UUID:        uuid_uuid.String(),
			Description: "blue-erp Description",
			Active:      BoolPtr(true),
		},
	}

	groups := []blue_admin_models.Group{
		{
			Name:        "blue-erp-superadmin",
			Description: "blue-erp superuser role",
			Active:      BoolPtr(true),
		},
	}

	scopes := []blue_admin_models.Scope{
		{
			Name:        "blue-erp-customer:read",
			Description: "blue-erp Read customer",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-customer:create",
			Description: "blue-erp Create customer",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-customer:update",
			Description: "blue-erp Update customer",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-customer:delete",
			Description: "blue-erp Delete customer",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoice:read",
			Description: "blue-erp Read invoice",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoice:create",
			Description: "blue-erp Create invoice",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoice:update",
			Description: "blue-erp Update invoice",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoice:delete",
			Description: "blue-erp Delete invoice",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoiceline:read",
			Description: "blue-erp Read invoiceline",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoiceline:create",
			Description: "blue-erp Create invoiceline",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoiceline:update",
			Description: "blue-erp Update invoiceline",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-invoiceline:delete",
			Description: "blue-erp Delete invoiceline",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-journalentry:read",
			Description: "blue-erp Read journalentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-journalentry:create",
			Description: "blue-erp Create journalentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-journalentry:update",
			Description: "blue-erp Update journalentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-journalentry:delete",
			Description: "blue-erp Delete journalentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-ledgerentry:read",
			Description: "blue-erp Read ledgerentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-ledgerentry:create",
			Description: "blue-erp Create ledgerentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-ledgerentry:update",
			Description: "blue-erp Update ledgerentry",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-erp-ledgerentry:delete",
			Description: "blue-erp Delete ledgerentry",
			Active:      BoolPtr(true),
		},
	}

	resources := []blue_admin_models.Resource{
		{
			Name:        "blue_erp_can_view_customer",
			Description: "Allows viewing of customer",
			Method:      "GET",
			RoutePath:   "/blue_erp/customer",
		},
		{
			Name:        "blue_erp_can_view_customer_single",
			Description: "Allows viewing of customer (single)",
			Method:      "GET",
			RoutePath:   "/blue_erp/customer/:customer_id",
		},
		{
			Name:        "blue_erp_can_add_customer",
			Description: "Allows creating of customer",
			Method:      "POST",
			RoutePath:   "/blue_erp/customer",
		},
		{
			Name:        "blue_erp_can_change_customer",
			Description: "Allows Updating of customer",
			Method:      "PATCH",
			RoutePath:   "/blue_erp/customer/:customer_id",
		},
		{
			Name:        "blue_erp_can_delete_customer",
			Description: "Allows Deleting of customer",
			Method:      "DELETE",
			RoutePath:   "/blue_erp/customer/:customer_id",
		},

		{
			Name:        "blue_erp_can_view_invoice_relation_customer",
			Description: "Allows Getting of invoices of customer",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicecustomer/:customer_id",
		},
		{
			Name:        "blue_erp_can_view_invoices_complement_customer",
			Description: "Allows Getting of all invoices not attached to customer",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicecomplementcustomer/:customer_id",
		},
		{
			Name:        "blue_erp_can_view_invoices_attached_customer",
			Description: "Allows Getting of all invoices of customer",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicenoncomplementcustomer/:customer_id",
		},
		{
			Name:        "blue_erp_can_add_invoices_attached_customer",
			Description: "Allows Adding invoices to customer",
			Method:      "POST",
			RoutePath:   "/invoicecustomer/:invoice_id/:customer_id",
		},
		{
			Name:        "blue_erp_can_delete_invoices_attached_customer",
			Description: "Allows Removing of invoice from customer",
			Method:      "DELETE",
			RoutePath:   "/invoicecustomer/:invoice_id/:customer_id",
		},

		{
			Name:        "blue_erp_can_view_invoice",
			Description: "Allows viewing of invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoice",
		},
		{
			Name:        "blue_erp_can_view_invoice_single",
			Description: "Allows viewing of invoice (single)",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_add_invoice",
			Description: "Allows creating of invoice",
			Method:      "POST",
			RoutePath:   "/blue_erp/invoice",
		},
		{
			Name:        "blue_erp_can_change_invoice",
			Description: "Allows Updating of invoice",
			Method:      "PATCH",
			RoutePath:   "/blue_erp/invoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_delete_invoice",
			Description: "Allows Deleting of invoice",
			Method:      "DELETE",
			RoutePath:   "/blue_erp/invoice/:invoice_id",
		},

		{
			Name:        "blue_erp_can_view_invoiceline_relation_invoice",
			Description: "Allows Getting of invoicelines of invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicelineinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_view_invoicelines_complement_invoice",
			Description: "Allows Getting of all invoicelines not attached to invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicelinecomplementinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_view_invoicelines_attached_invoice",
			Description: "Allows Getting of all invoicelines of invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoicelinenoncomplementinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_add_invoicelines_attached_invoice",
			Description: "Allows Adding invoicelines to invoice",
			Method:      "POST",
			RoutePath:   "/invoicelineinvoice/:invoiceline_id/:invoice_id",
		},
		{
			Name:        "blue_erp_can_delete_invoicelines_attached_invoice",
			Description: "Allows Removing of invoiceline from invoice",
			Method:      "DELETE",
			RoutePath:   "/invoicelineinvoice/:invoiceline_id/:invoice_id",
		},

		{
			Name:        "blue_erp_can_view_journalentry_relation_invoice",
			Description: "Allows Getting of journalentrys of invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentryinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_view_journalentrys_complement_invoice",
			Description: "Allows Getting of all journalentrys not attached to invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentrycomplementinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_view_journalentrys_attached_invoice",
			Description: "Allows Getting of all journalentrys of invoice",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentrynoncomplementinvoice/:invoice_id",
		},
		{
			Name:        "blue_erp_can_add_journalentrys_attached_invoice",
			Description: "Allows Adding journalentrys to invoice",
			Method:      "POST",
			RoutePath:   "/journalentryinvoice/:journalentry_id/:invoice_id",
		},
		{
			Name:        "blue_erp_can_delete_journalentrys_attached_invoice",
			Description: "Allows Removing of journalentry from invoice",
			Method:      "DELETE",
			RoutePath:   "/journalentryinvoice/:journalentry_id/:invoice_id",
		},

		{
			Name:        "blue_erp_can_view_invoiceline",
			Description: "Allows viewing of invoiceline",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoiceline",
		},
		{
			Name:        "blue_erp_can_view_invoiceline_single",
			Description: "Allows viewing of invoiceline (single)",
			Method:      "GET",
			RoutePath:   "/blue_erp/invoiceline/:invoiceline_id",
		},
		{
			Name:        "blue_erp_can_add_invoiceline",
			Description: "Allows creating of invoiceline",
			Method:      "POST",
			RoutePath:   "/blue_erp/invoiceline",
		},
		{
			Name:        "blue_erp_can_change_invoiceline",
			Description: "Allows Updating of invoiceline",
			Method:      "PATCH",
			RoutePath:   "/blue_erp/invoiceline/:invoiceline_id",
		},
		{
			Name:        "blue_erp_can_delete_invoiceline",
			Description: "Allows Deleting of invoiceline",
			Method:      "DELETE",
			RoutePath:   "/blue_erp/invoiceline/:invoiceline_id",
		},

		{
			Name:        "blue_erp_can_view_journalentry",
			Description: "Allows viewing of journalentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentry",
		},
		{
			Name:        "blue_erp_can_view_journalentry_single",
			Description: "Allows viewing of journalentry (single)",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentry/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_add_journalentry",
			Description: "Allows creating of journalentry",
			Method:      "POST",
			RoutePath:   "/blue_erp/journalentry",
		},
		{
			Name:        "blue_erp_can_change_journalentry",
			Description: "Allows Updating of journalentry",
			Method:      "PATCH",
			RoutePath:   "/blue_erp/journalentry/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_delete_journalentry",
			Description: "Allows Deleting of journalentry",
			Method:      "DELETE",
			RoutePath:   "/blue_erp/journalentry/:journalentry_id",
		},

		{
			Name:        "blue_erp_can_view_ledgerentry_relation_journalentry",
			Description: "Allows Getting of ledgerentrys of journalentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/ledgerentryjournalentry/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_view_ledgerentrys_complement_journalentry",
			Description: "Allows Getting of all ledgerentrys not attached to journalentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/ledgerentrycomplementjournalentry/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_view_ledgerentrys_attached_journalentry",
			Description: "Allows Getting of all ledgerentrys of journalentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/ledgerentrynoncomplementjournalentry/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_add_ledgerentrys_attached_journalentry",
			Description: "Allows Adding ledgerentrys to journalentry",
			Method:      "POST",
			RoutePath:   "/ledgerentryjournalentry/:ledgerentry_id/:journalentry_id",
		},
		{
			Name:        "blue_erp_can_delete_ledgerentrys_attached_journalentry",
			Description: "Allows Removing of ledgerentry from journalentry",
			Method:      "DELETE",
			RoutePath:   "/ledgerentryjournalentry/:ledgerentry_id/:journalentry_id",
		},

		{
			Name:        "blue_erp_can_view_ledgerentry",
			Description: "Allows viewing of ledgerentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/ledgerentry",
		},
		{
			Name:        "blue_erp_can_view_ledgerentry_single",
			Description: "Allows viewing of ledgerentry (single)",
			Method:      "GET",
			RoutePath:   "/blue_erp/ledgerentry/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_add_ledgerentry",
			Description: "Allows creating of ledgerentry",
			Method:      "POST",
			RoutePath:   "/blue_erp/ledgerentry",
		},
		{
			Name:        "blue_erp_can_change_ledgerentry",
			Description: "Allows Updating of ledgerentry",
			Method:      "PATCH",
			RoutePath:   "/blue_erp/ledgerentry/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_delete_ledgerentry",
			Description: "Allows Deleting of ledgerentry",
			Method:      "DELETE",
			RoutePath:   "/blue_erp/ledgerentry/:ledgerentry_id",
		},

		{
			Name:        "blue_erp_can_view_journalentry_relation_ledgerentry",
			Description: "Allows Getting of journalentrys of ledgerentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentryledgerentry/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_view_journalentrys_complement_ledgerentry",
			Description: "Allows Getting of all journalentrys not attached to ledgerentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentrycomplementledgerentry/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_view_journalentrys_attached_ledgerentry",
			Description: "Allows Getting of all journalentrys of ledgerentry",
			Method:      "GET",
			RoutePath:   "/blue_erp/journalentrynoncomplementledgerentry/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_add_journalentrys_attached_ledgerentry",
			Description: "Allows Adding journalentrys to ledgerentry",
			Method:      "POST",
			RoutePath:   "/journalentryledgerentry/:journalentry_id/:ledgerentry_id",
		},
		{
			Name:        "blue_erp_can_delete_journalentrys_attached_ledgerentry",
			Description: "Allows Removing of journalentry from ledgerentry",
			Method:      "DELETE",
			RoutePath:   "/journalentryledgerentry/:journalentry_id/:ledgerentry_id",
		},
	}

	// ########################
	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&apps).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&groups).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&scopes).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	if err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&resources).Error; err != nil {
		log.Fatalf("Failed to create resources: %v", err)
		return
	}

	// commit transaction
	db.Commit()

	log.Println("Successfully created apps, groups and scopes")
}
