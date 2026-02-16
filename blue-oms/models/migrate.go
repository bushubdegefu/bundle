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

	dbbundle, err := database.ReturnSession("blue_oms", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection Opened to Database")

	// ✅ Enable foreign keys (only needed for SQLite)
	if cfg.Get(fmt.Sprintf("%v_DB_TYPE", strings.ToUpper("blue_oms"))) == "sqlite" {
		if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
			log.Fatalf("Failed to enable foreign keys: %v", err)
		}
		fmt.Println("Foreign keys enabled for SQLite")
	}

	if err := db.AutoMigrate(
		&Order{},
		&OrderItem{},
		&Payment{},
		&Refund{},
		&Shipment{},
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
			&Order{},
			&OrderItem{},
			&Payment{},
			&Refund{},
			&Shipment{},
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
			Name:        "blue-oms",
			UUID:        uuid_uuid.String(),
			Description: "blue-oms Description",
			Active:      BoolPtr(true),
		},
	}

	groups := []blue_admin_models.Group{
		{
			Name:        "blue-oms-superadmin",
			Description: "blue-oms superuser role",
			Active:      BoolPtr(true),
		},
	}

	scopes := []blue_admin_models.Scope{
		{
			Name:        "blue-oms-order:read",
			Description: "blue-oms Read order",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-order:create",
			Description: "blue-oms Create order",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-order:update",
			Description: "blue-oms Update order",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-order:delete",
			Description: "blue-oms Delete order",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-orderitem:read",
			Description: "blue-oms Read orderitem",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-orderitem:create",
			Description: "blue-oms Create orderitem",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-orderitem:update",
			Description: "blue-oms Update orderitem",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-orderitem:delete",
			Description: "blue-oms Delete orderitem",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-payment:read",
			Description: "blue-oms Read payment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-payment:create",
			Description: "blue-oms Create payment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-payment:update",
			Description: "blue-oms Update payment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-payment:delete",
			Description: "blue-oms Delete payment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-refund:read",
			Description: "blue-oms Read refund",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-refund:create",
			Description: "blue-oms Create refund",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-refund:update",
			Description: "blue-oms Update refund",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-refund:delete",
			Description: "blue-oms Delete refund",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-shipment:read",
			Description: "blue-oms Read shipment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-shipment:create",
			Description: "blue-oms Create shipment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-shipment:update",
			Description: "blue-oms Update shipment",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-oms-shipment:delete",
			Description: "blue-oms Delete shipment",
			Active:      BoolPtr(true),
		},
	}

	resources := []blue_admin_models.Resource{
		{
			Name:        "blue_oms_can_view_order",
			Description: "Allows viewing of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/order",
		},
		{
			Name:        "blue_oms_can_view_order_single",
			Description: "Allows viewing of order (single)",
			Method:      "GET",
			RoutePath:   "/blue_oms/order/:order_id",
		},
		{
			Name:        "blue_oms_can_add_order",
			Description: "Allows creating of order",
			Method:      "POST",
			RoutePath:   "/blue_oms/order",
		},
		{
			Name:        "blue_oms_can_change_order",
			Description: "Allows Updating of order",
			Method:      "PATCH",
			RoutePath:   "/blue_oms/order/:order_id",
		},
		{
			Name:        "blue_oms_can_delete_order",
			Description: "Allows Deleting of order",
			Method:      "DELETE",
			RoutePath:   "/blue_oms/order/:order_id",
		},

		{
			Name:        "blue_oms_can_view_orderitem_relation_order",
			Description: "Allows Getting of orderitems of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderitemorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_orderitems_complement_order",
			Description: "Allows Getting of all orderitems not attached to order",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderitemcomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_orderitems_attached_order",
			Description: "Allows Getting of all orderitems of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderitemnoncomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_add_orderitems_attached_order",
			Description: "Allows Adding orderitems to order",
			Method:      "POST",
			RoutePath:   "/orderitemorder/:orderitem_id/:order_id",
		},
		{
			Name:        "blue_oms_can_delete_orderitems_attached_order",
			Description: "Allows Removing of orderitem from order",
			Method:      "DELETE",
			RoutePath:   "/orderitemorder/:orderitem_id/:order_id",
		},

		{
			Name:        "blue_oms_can_view_payment_relation_order",
			Description: "Allows Getting of payments of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_payments_complement_order",
			Description: "Allows Getting of all payments not attached to order",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentcomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_payments_attached_order",
			Description: "Allows Getting of all payments of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentnoncomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_add_payments_attached_order",
			Description: "Allows Adding payments to order",
			Method:      "POST",
			RoutePath:   "/paymentorder/:payment_id/:order_id",
		},
		{
			Name:        "blue_oms_can_delete_payments_attached_order",
			Description: "Allows Removing of payment from order",
			Method:      "DELETE",
			RoutePath:   "/paymentorder/:payment_id/:order_id",
		},

		{
			Name:        "blue_oms_can_view_shipment_relation_order",
			Description: "Allows Getting of shipments of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/shipmentorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_shipments_complement_order",
			Description: "Allows Getting of all shipments not attached to order",
			Method:      "GET",
			RoutePath:   "/blue_oms/shipmentcomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_shipments_attached_order",
			Description: "Allows Getting of all shipments of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/shipmentnoncomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_add_shipments_attached_order",
			Description: "Allows Adding shipments to order",
			Method:      "POST",
			RoutePath:   "/shipmentorder/:shipment_id/:order_id",
		},
		{
			Name:        "blue_oms_can_delete_shipments_attached_order",
			Description: "Allows Removing of shipment from order",
			Method:      "DELETE",
			RoutePath:   "/shipmentorder/:shipment_id/:order_id",
		},

		{
			Name:        "blue_oms_can_view_refund_relation_order",
			Description: "Allows Getting of refunds of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_refunds_complement_order",
			Description: "Allows Getting of all refunds not attached to order",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundcomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_view_refunds_attached_order",
			Description: "Allows Getting of all refunds of order",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundnoncomplementorder/:order_id",
		},
		{
			Name:        "blue_oms_can_add_refunds_attached_order",
			Description: "Allows Adding refunds to order",
			Method:      "POST",
			RoutePath:   "/refundorder/:refund_id/:order_id",
		},
		{
			Name:        "blue_oms_can_delete_refunds_attached_order",
			Description: "Allows Removing of refund from order",
			Method:      "DELETE",
			RoutePath:   "/refundorder/:refund_id/:order_id",
		},

		{
			Name:        "blue_oms_can_view_orderitem",
			Description: "Allows viewing of orderitem",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderitem",
		},
		{
			Name:        "blue_oms_can_view_orderitem_single",
			Description: "Allows viewing of orderitem (single)",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderitem/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_add_orderitem",
			Description: "Allows creating of orderitem",
			Method:      "POST",
			RoutePath:   "/blue_oms/orderitem",
		},
		{
			Name:        "blue_oms_can_change_orderitem",
			Description: "Allows Updating of orderitem",
			Method:      "PATCH",
			RoutePath:   "/blue_oms/orderitem/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_delete_orderitem",
			Description: "Allows Deleting of orderitem",
			Method:      "DELETE",
			RoutePath:   "/blue_oms/orderitem/:orderitem_id",
		},

		{
			Name:        "blue_oms_can_view_order_relation_orderitem",
			Description: "Allows Getting of orders of orderitem",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderorderitem/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_view_orders_complement_orderitem",
			Description: "Allows Getting of all orders not attached to orderitem",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordercomplementorderitem/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_view_orders_attached_orderitem",
			Description: "Allows Getting of all orders of orderitem",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordernoncomplementorderitem/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_add_orders_attached_orderitem",
			Description: "Allows Adding orders to orderitem",
			Method:      "POST",
			RoutePath:   "/orderorderitem/:order_id/:orderitem_id",
		},
		{
			Name:        "blue_oms_can_delete_orders_attached_orderitem",
			Description: "Allows Removing of order from orderitem",
			Method:      "DELETE",
			RoutePath:   "/orderorderitem/:order_id/:orderitem_id",
		},

		{
			Name:        "blue_oms_can_view_payment",
			Description: "Allows viewing of payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/payment",
		},
		{
			Name:        "blue_oms_can_view_payment_single",
			Description: "Allows viewing of payment (single)",
			Method:      "GET",
			RoutePath:   "/blue_oms/payment/:payment_id",
		},
		{
			Name:        "blue_oms_can_add_payment",
			Description: "Allows creating of payment",
			Method:      "POST",
			RoutePath:   "/blue_oms/payment",
		},
		{
			Name:        "blue_oms_can_change_payment",
			Description: "Allows Updating of payment",
			Method:      "PATCH",
			RoutePath:   "/blue_oms/payment/:payment_id",
		},
		{
			Name:        "blue_oms_can_delete_payment",
			Description: "Allows Deleting of payment",
			Method:      "DELETE",
			RoutePath:   "/blue_oms/payment/:payment_id",
		},

		{
			Name:        "blue_oms_can_view_order_relation_payment",
			Description: "Allows Getting of orders of payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_view_orders_complement_payment",
			Description: "Allows Getting of all orders not attached to payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordercomplementpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_view_orders_attached_payment",
			Description: "Allows Getting of all orders of payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordernoncomplementpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_add_orders_attached_payment",
			Description: "Allows Adding orders to payment",
			Method:      "POST",
			RoutePath:   "/orderpayment/:order_id/:payment_id",
		},
		{
			Name:        "blue_oms_can_delete_orders_attached_payment",
			Description: "Allows Removing of order from payment",
			Method:      "DELETE",
			RoutePath:   "/orderpayment/:order_id/:payment_id",
		},

		{
			Name:        "blue_oms_can_view_refund_relation_payment",
			Description: "Allows Getting of refunds of payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_view_refunds_complement_payment",
			Description: "Allows Getting of all refunds not attached to payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundcomplementpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_view_refunds_attached_payment",
			Description: "Allows Getting of all refunds of payment",
			Method:      "GET",
			RoutePath:   "/blue_oms/refundnoncomplementpayment/:payment_id",
		},
		{
			Name:        "blue_oms_can_add_refunds_attached_payment",
			Description: "Allows Adding refunds to payment",
			Method:      "POST",
			RoutePath:   "/refundpayment/:refund_id/:payment_id",
		},
		{
			Name:        "blue_oms_can_delete_refunds_attached_payment",
			Description: "Allows Removing of refund from payment",
			Method:      "DELETE",
			RoutePath:   "/refundpayment/:refund_id/:payment_id",
		},

		{
			Name:        "blue_oms_can_view_refund",
			Description: "Allows viewing of refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/refund",
		},
		{
			Name:        "blue_oms_can_view_refund_single",
			Description: "Allows viewing of refund (single)",
			Method:      "GET",
			RoutePath:   "/blue_oms/refund/:refund_id",
		},
		{
			Name:        "blue_oms_can_add_refund",
			Description: "Allows creating of refund",
			Method:      "POST",
			RoutePath:   "/blue_oms/refund",
		},
		{
			Name:        "blue_oms_can_change_refund",
			Description: "Allows Updating of refund",
			Method:      "PATCH",
			RoutePath:   "/blue_oms/refund/:refund_id",
		},
		{
			Name:        "blue_oms_can_delete_refund",
			Description: "Allows Deleting of refund",
			Method:      "DELETE",
			RoutePath:   "/blue_oms/refund/:refund_id",
		},

		{
			Name:        "blue_oms_can_view_order_relation_refund",
			Description: "Allows Getting of orders of refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/orderrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_view_orders_complement_refund",
			Description: "Allows Getting of all orders not attached to refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordercomplementrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_view_orders_attached_refund",
			Description: "Allows Getting of all orders of refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordernoncomplementrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_add_orders_attached_refund",
			Description: "Allows Adding orders to refund",
			Method:      "POST",
			RoutePath:   "/orderrefund/:order_id/:refund_id",
		},
		{
			Name:        "blue_oms_can_delete_orders_attached_refund",
			Description: "Allows Removing of order from refund",
			Method:      "DELETE",
			RoutePath:   "/orderrefund/:order_id/:refund_id",
		},

		{
			Name:        "blue_oms_can_view_payment_relation_refund",
			Description: "Allows Getting of payments of refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_view_payments_complement_refund",
			Description: "Allows Getting of all payments not attached to refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentcomplementrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_view_payments_attached_refund",
			Description: "Allows Getting of all payments of refund",
			Method:      "GET",
			RoutePath:   "/blue_oms/paymentnoncomplementrefund/:refund_id",
		},
		{
			Name:        "blue_oms_can_add_payments_attached_refund",
			Description: "Allows Adding payments to refund",
			Method:      "POST",
			RoutePath:   "/paymentrefund/:payment_id/:refund_id",
		},
		{
			Name:        "blue_oms_can_delete_payments_attached_refund",
			Description: "Allows Removing of payment from refund",
			Method:      "DELETE",
			RoutePath:   "/paymentrefund/:payment_id/:refund_id",
		},

		{
			Name:        "blue_oms_can_view_shipment",
			Description: "Allows viewing of shipment",
			Method:      "GET",
			RoutePath:   "/blue_oms/shipment",
		},
		{
			Name:        "blue_oms_can_view_shipment_single",
			Description: "Allows viewing of shipment (single)",
			Method:      "GET",
			RoutePath:   "/blue_oms/shipment/:shipment_id",
		},
		{
			Name:        "blue_oms_can_add_shipment",
			Description: "Allows creating of shipment",
			Method:      "POST",
			RoutePath:   "/blue_oms/shipment",
		},
		{
			Name:        "blue_oms_can_change_shipment",
			Description: "Allows Updating of shipment",
			Method:      "PATCH",
			RoutePath:   "/blue_oms/shipment/:shipment_id",
		},
		{
			Name:        "blue_oms_can_delete_shipment",
			Description: "Allows Deleting of shipment",
			Method:      "DELETE",
			RoutePath:   "/blue_oms/shipment/:shipment_id",
		},

		{
			Name:        "blue_oms_can_view_order_relation_shipment",
			Description: "Allows Getting of orders of shipment",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordershipment/:shipment_id",
		},
		{
			Name:        "blue_oms_can_view_orders_complement_shipment",
			Description: "Allows Getting of all orders not attached to shipment",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordercomplementshipment/:shipment_id",
		},
		{
			Name:        "blue_oms_can_view_orders_attached_shipment",
			Description: "Allows Getting of all orders of shipment",
			Method:      "GET",
			RoutePath:   "/blue_oms/ordernoncomplementshipment/:shipment_id",
		},
		{
			Name:        "blue_oms_can_add_orders_attached_shipment",
			Description: "Allows Adding orders to shipment",
			Method:      "POST",
			RoutePath:   "/ordershipment/:order_id/:shipment_id",
		},
		{
			Name:        "blue_oms_can_delete_orders_attached_shipment",
			Description: "Allows Removing of order from shipment",
			Method:      "DELETE",
			RoutePath:   "/ordershipment/:order_id/:shipment_id",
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
