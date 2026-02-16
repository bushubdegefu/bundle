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

	dbbundle, err := database.ReturnSession("blue_inventory", cfg, logger)
	db := dbbundle.Gorm
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection Opened to Database")

	// ✅ Enable foreign keys (only needed for SQLite)
	if cfg.Get(fmt.Sprintf("%v_DB_TYPE", strings.ToUpper("blue_inventory"))) == "sqlite" {
		if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
			log.Fatalf("Failed to enable foreign keys: %v", err)
		}
		fmt.Println("Foreign keys enabled for SQLite")
	}

	if err := db.AutoMigrate(
		&Warehouse{},
		&Product{},
		&Stock{},
		&StockMovement{},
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
			&Warehouse{},
			&Product{},
			&Stock{},
			&StockMovement{},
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
			Name:        "blue-inventory",
			UUID:        uuid_uuid.String(),
			Description: "blue-inventory Description",
			Active:      BoolPtr(true),
		},
	}

	groups := []blue_admin_models.Group{
		{
			Name:        "blue-inventory-superadmin",
			Description: "blue-inventory superuser role",
			Active:      BoolPtr(true),
		},
	}

	scopes := []blue_admin_models.Scope{
		{
			Name:        "blue-inventory-warehouse:read",
			Description: "blue-inventory Read warehouse",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-warehouse:create",
			Description: "blue-inventory Create warehouse",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-warehouse:update",
			Description: "blue-inventory Update warehouse",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-warehouse:delete",
			Description: "blue-inventory Delete warehouse",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-product:read",
			Description: "blue-inventory Read product",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-product:create",
			Description: "blue-inventory Create product",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-product:update",
			Description: "blue-inventory Update product",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-product:delete",
			Description: "blue-inventory Delete product",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stock:read",
			Description: "blue-inventory Read stock",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stock:create",
			Description: "blue-inventory Create stock",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stock:update",
			Description: "blue-inventory Update stock",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stock:delete",
			Description: "blue-inventory Delete stock",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stockmovement:read",
			Description: "blue-inventory Read stockmovement",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stockmovement:create",
			Description: "blue-inventory Create stockmovement",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stockmovement:update",
			Description: "blue-inventory Update stockmovement",
			Active:      BoolPtr(true),
		},
		{
			Name:        "blue-inventory-stockmovement:delete",
			Description: "blue-inventory Delete stockmovement",
			Active:      BoolPtr(true),
		},
	}

	resources := []blue_admin_models.Resource{
		{
			Name:        "blue_inventory_can_view_warehouse",
			Description: "Allows viewing of warehouse",
			Method:      "GET",
			RoutePath:   "/blue_inventory/warehouse",
		},
		{
			Name:        "blue_inventory_can_view_warehouse_single",
			Description: "Allows viewing of warehouse (single)",
			Method:      "GET",
			RoutePath:   "/blue_inventory/warehouse/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_add_warehouse",
			Description: "Allows creating of warehouse",
			Method:      "POST",
			RoutePath:   "/blue_inventory/warehouse",
		},
		{
			Name:        "blue_inventory_can_change_warehouse",
			Description: "Allows Updating of warehouse",
			Method:      "PATCH",
			RoutePath:   "/blue_inventory/warehouse/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_delete_warehouse",
			Description: "Allows Deleting of warehouse",
			Method:      "DELETE",
			RoutePath:   "/blue_inventory/warehouse/:warehouse_id",
		},

		{
			Name:        "blue_inventory_can_view_stock_relation_warehouse",
			Description: "Allows Getting of stocks of warehouse",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockwarehouse/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_complement_warehouse",
			Description: "Allows Getting of all stocks not attached to warehouse",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockcomplementwarehouse/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_attached_warehouse",
			Description: "Allows Getting of all stocks of warehouse",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stocknoncomplementwarehouse/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_add_stocks_attached_warehouse",
			Description: "Allows Adding stocks to warehouse",
			Method:      "POST",
			RoutePath:   "/stockwarehouse/:stock_id/:warehouse_id",
		},
		{
			Name:        "blue_inventory_can_delete_stocks_attached_warehouse",
			Description: "Allows Removing of stock from warehouse",
			Method:      "DELETE",
			RoutePath:   "/stockwarehouse/:stock_id/:warehouse_id",
		},

		{
			Name:        "blue_inventory_can_view_product",
			Description: "Allows viewing of product",
			Method:      "GET",
			RoutePath:   "/blue_inventory/product",
		},
		{
			Name:        "blue_inventory_can_view_product_single",
			Description: "Allows viewing of product (single)",
			Method:      "GET",
			RoutePath:   "/blue_inventory/product/:product_id",
		},
		{
			Name:        "blue_inventory_can_add_product",
			Description: "Allows creating of product",
			Method:      "POST",
			RoutePath:   "/blue_inventory/product",
		},
		{
			Name:        "blue_inventory_can_change_product",
			Description: "Allows Updating of product",
			Method:      "PATCH",
			RoutePath:   "/blue_inventory/product/:product_id",
		},
		{
			Name:        "blue_inventory_can_delete_product",
			Description: "Allows Deleting of product",
			Method:      "DELETE",
			RoutePath:   "/blue_inventory/product/:product_id",
		},

		{
			Name:        "blue_inventory_can_view_stock_relation_product",
			Description: "Allows Getting of stocks of product",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockproduct/:product_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_complement_product",
			Description: "Allows Getting of all stocks not attached to product",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockcomplementproduct/:product_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_attached_product",
			Description: "Allows Getting of all stocks of product",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stocknoncomplementproduct/:product_id",
		},
		{
			Name:        "blue_inventory_can_add_stocks_attached_product",
			Description: "Allows Adding stocks to product",
			Method:      "POST",
			RoutePath:   "/stockproduct/:stock_id/:product_id",
		},
		{
			Name:        "blue_inventory_can_delete_stocks_attached_product",
			Description: "Allows Removing of stock from product",
			Method:      "DELETE",
			RoutePath:   "/stockproduct/:stock_id/:product_id",
		},

		{
			Name:        "blue_inventory_can_view_stock",
			Description: "Allows viewing of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stock",
		},
		{
			Name:        "blue_inventory_can_view_stock_single",
			Description: "Allows viewing of stock (single)",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_add_stock",
			Description: "Allows creating of stock",
			Method:      "POST",
			RoutePath:   "/blue_inventory/stock",
		},
		{
			Name:        "blue_inventory_can_change_stock",
			Description: "Allows Updating of stock",
			Method:      "PATCH",
			RoutePath:   "/blue_inventory/stock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_delete_stock",
			Description: "Allows Deleting of stock",
			Method:      "DELETE",
			RoutePath:   "/blue_inventory/stock/:stock_id",
		},

		{
			Name:        "blue_inventory_can_view_product_relation_stock",
			Description: "Allows Getting of products of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/productstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_products_complement_stock",
			Description: "Allows Getting of all products not attached to stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/productcomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_products_attached_stock",
			Description: "Allows Getting of all products of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/productnoncomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_add_products_attached_stock",
			Description: "Allows Adding products to stock",
			Method:      "POST",
			RoutePath:   "/productstock/:product_id/:stock_id",
		},
		{
			Name:        "blue_inventory_can_delete_products_attached_stock",
			Description: "Allows Removing of product from stock",
			Method:      "DELETE",
			RoutePath:   "/productstock/:product_id/:stock_id",
		},

		{
			Name:        "blue_inventory_can_view_warehouse_relation_stock",
			Description: "Allows Getting of warehouses of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/warehousestock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_warehouses_complement_stock",
			Description: "Allows Getting of all warehouses not attached to stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/warehousecomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_warehouses_attached_stock",
			Description: "Allows Getting of all warehouses of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/warehousenoncomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_add_warehouses_attached_stock",
			Description: "Allows Adding warehouses to stock",
			Method:      "POST",
			RoutePath:   "/warehousestock/:warehouse_id/:stock_id",
		},
		{
			Name:        "blue_inventory_can_delete_warehouses_attached_stock",
			Description: "Allows Removing of warehouse from stock",
			Method:      "DELETE",
			RoutePath:   "/warehousestock/:warehouse_id/:stock_id",
		},

		{
			Name:        "blue_inventory_can_view_stockmovement_relation_stock",
			Description: "Allows Getting of stockmovements of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockmovementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_stockmovements_complement_stock",
			Description: "Allows Getting of all stockmovements not attached to stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockmovementcomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_view_stockmovements_attached_stock",
			Description: "Allows Getting of all stockmovements of stock",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockmovementnoncomplementstock/:stock_id",
		},
		{
			Name:        "blue_inventory_can_add_stockmovements_attached_stock",
			Description: "Allows Adding stockmovements to stock",
			Method:      "POST",
			RoutePath:   "/stockmovementstock/:stockmovement_id/:stock_id",
		},
		{
			Name:        "blue_inventory_can_delete_stockmovements_attached_stock",
			Description: "Allows Removing of stockmovement from stock",
			Method:      "DELETE",
			RoutePath:   "/stockmovementstock/:stockmovement_id/:stock_id",
		},

		{
			Name:        "blue_inventory_can_view_stockmovement",
			Description: "Allows viewing of stockmovement",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockmovement",
		},
		{
			Name:        "blue_inventory_can_view_stockmovement_single",
			Description: "Allows viewing of stockmovement (single)",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockmovement/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_add_stockmovement",
			Description: "Allows creating of stockmovement",
			Method:      "POST",
			RoutePath:   "/blue_inventory/stockmovement",
		},
		{
			Name:        "blue_inventory_can_change_stockmovement",
			Description: "Allows Updating of stockmovement",
			Method:      "PATCH",
			RoutePath:   "/blue_inventory/stockmovement/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_delete_stockmovement",
			Description: "Allows Deleting of stockmovement",
			Method:      "DELETE",
			RoutePath:   "/blue_inventory/stockmovement/:stockmovement_id",
		},

		{
			Name:        "blue_inventory_can_view_stock_relation_stockmovement",
			Description: "Allows Getting of stocks of stockmovement",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockstockmovement/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_complement_stockmovement",
			Description: "Allows Getting of all stocks not attached to stockmovement",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stockcomplementstockmovement/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_view_stocks_attached_stockmovement",
			Description: "Allows Getting of all stocks of stockmovement",
			Method:      "GET",
			RoutePath:   "/blue_inventory/stocknoncomplementstockmovement/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_add_stocks_attached_stockmovement",
			Description: "Allows Adding stocks to stockmovement",
			Method:      "POST",
			RoutePath:   "/stockstockmovement/:stock_id/:stockmovement_id",
		},
		{
			Name:        "blue_inventory_can_delete_stocks_attached_stockmovement",
			Description: "Allows Removing of stock from stockmovement",
			Method:      "DELETE",
			RoutePath:   "/stockstockmovement/:stock_id/:stockmovement_id",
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
