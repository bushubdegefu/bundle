package blue_inventory

//	@title			Swagger blue-inventory API
//	@version		0.1
//	@description	This is blue-inventory API OPENAPI Documentation.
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
	"github.com/bushubdegefu/blue-bundle/blue-inventory/controllers"
	"github.com/gofiber/fiber/v3"
)

// Please Note the sequence you mount the middlewares
func SetupRoutes(app *fiber.App, ctrls *controllers.BlueInventoryController) {

	// then authentication middlware
	gapp := app.Group("/api/v1/blue_inventory")

	gapp.Get("/warehouse", ctrls.GetWarehouses).Name("blue_inventory_can_view_warehouse")
	gapp.Get("/warehouse/:warehouse_id", ctrls.GetWarehouseByID).Name("blue_inventory_can_view_warehouse")
	gapp.Post("/warehouse", ctrls.PostWarehouse).Name("blue_inventory_can_add_warehouse")
	gapp.Patch("/warehouse/:warehouse_id", ctrls.PatchWarehouse).Name("blue_inventory_can_change_warehouse")
	gapp.Delete("/warehouse/:warehouse_id", ctrls.DeleteWarehouse).Name("blue_inventory_can_delete_warehouse")

	gapp.Post("/warehousestock/:stock_id/:warehouse_id", ctrls.AddStockToWarehouse).Name("blue_inventory_can_add_stock")
	gapp.Delete("/warehousestock/:stock_id/:warehouse_id", ctrls.DeleteStockFromWarehouse).Name("blue_inventory_can_delete_stock")
	gapp.Get("/warehousestock/:warehouse_id", ctrls.GetStocksOfWarehouses).Name("blue_inventory_can_view_stock")
	gapp.Get("/stocknoncomplementwarehouse/:warehouse_id", ctrls.GetAllStocksOfWarehouses).Name("blue_inventory_can_view_stockcomplement")
	gapp.Get("/stockcomplementwarehouse/:warehouse_id", ctrls.GetStockComplementWarehouses).Name("blue_inventory_can_view_stockcomplement")

	gapp.Get("/product", ctrls.GetProducts).Name("blue_inventory_can_view_product")
	gapp.Get("/product/:product_id", ctrls.GetProductByID).Name("blue_inventory_can_view_product")
	gapp.Post("/product", ctrls.PostProduct).Name("blue_inventory_can_add_product")
	gapp.Patch("/product/:product_id", ctrls.PatchProduct).Name("blue_inventory_can_change_product")
	gapp.Delete("/product/:product_id", ctrls.DeleteProduct).Name("blue_inventory_can_delete_product")

	gapp.Post("/productstock/:stock_id/:product_id", ctrls.AddStockToProduct).Name("blue_inventory_can_add_stock")
	gapp.Delete("/productstock/:stock_id/:product_id", ctrls.DeleteStockFromProduct).Name("blue_inventory_can_delete_stock")
	gapp.Get("/productstock/:product_id", ctrls.GetStocksOfProducts).Name("blue_inventory_can_view_stock")
	gapp.Get("/stocknoncomplementproduct/:product_id", ctrls.GetAllStocksOfProducts).Name("blue_inventory_can_view_stockcomplement")
	gapp.Get("/stockcomplementproduct/:product_id", ctrls.GetStockComplementProducts).Name("blue_inventory_can_view_stockcomplement")

	gapp.Get("/stock", ctrls.GetStocks).Name("blue_inventory_can_view_stock")
	gapp.Get("/stock/:stock_id", ctrls.GetStockByID).Name("blue_inventory_can_view_stock")
	gapp.Post("/stock", ctrls.PostStock).Name("blue_inventory_can_add_stock")
	gapp.Patch("/stock/:stock_id", ctrls.PatchStock).Name("blue_inventory_can_change_stock")
	gapp.Delete("/stock/:stock_id", ctrls.DeleteStock).Name("blue_inventory_can_delete_stock")

	gapp.Post("/stockproduct/:product_id/:stock_id", ctrls.AddProductToStock).Name("blue_inventory_can_add_product")
	gapp.Delete("/stockproduct/:product_id/:stock_id", ctrls.DeleteProductFromStock).Name("blue_inventory_can_delete_product")
	gapp.Get("/stockproduct/:stock_id", ctrls.GetProductsOfStocks).Name("blue_inventory_can_view_product")
	gapp.Get("/productnoncomplementstock/:stock_id", ctrls.GetAllProductsOfStocks).Name("blue_inventory_can_view_productcomplement")
	gapp.Get("/productcomplementstock/:stock_id", ctrls.GetProductComplementStocks).Name("blue_inventory_can_view_productcomplement")

	gapp.Post("/stockwarehouse/:warehouse_id/:stock_id", ctrls.AddWarehouseToStock).Name("blue_inventory_can_add_warehouse")
	gapp.Delete("/stockwarehouse/:warehouse_id/:stock_id", ctrls.DeleteWarehouseFromStock).Name("blue_inventory_can_delete_warehouse")
	gapp.Get("/stockwarehouse/:stock_id", ctrls.GetWarehousesOfStocks).Name("blue_inventory_can_view_warehouse")
	gapp.Get("/warehousenoncomplementstock/:stock_id", ctrls.GetAllWarehousesOfStocks).Name("blue_inventory_can_view_warehousecomplement")
	gapp.Get("/warehousecomplementstock/:stock_id", ctrls.GetWarehouseComplementStocks).Name("blue_inventory_can_view_warehousecomplement")

	gapp.Post("/stockstockmovement/:stockmovement_id/:stock_id", ctrls.AddStockMovementToStock).Name("blue_inventory_can_add_stockmovement")
	gapp.Delete("/stockstockmovement/:stockmovement_id/:stock_id", ctrls.DeleteStockMovementFromStock).Name("blue_inventory_can_delete_stockmovement")
	gapp.Get("/stockstockmovement/:stock_id", ctrls.GetStockMovementsOfStocks).Name("blue_inventory_can_view_stockmovement")
	gapp.Get("/stockmovementnoncomplementstock/:stock_id", ctrls.GetAllStockMovementsOfStocks).Name("blue_inventory_can_view_stockmovementcomplement")
	gapp.Get("/stockmovementcomplementstock/:stock_id", ctrls.GetStockMovementComplementStocks).Name("blue_inventory_can_view_stockmovementcomplement")

	gapp.Get("/stockmovement", ctrls.GetStockMovements).Name("blue_inventory_can_view_stockmovement")
	gapp.Get("/stockmovement/:stockmovement_id", ctrls.GetStockMovementByID).Name("blue_inventory_can_view_stockmovement")
	gapp.Post("/stockmovement", ctrls.PostStockMovement).Name("blue_inventory_can_add_stockmovement")
	gapp.Patch("/stockmovement/:stockmovement_id", ctrls.PatchStockMovement).Name("blue_inventory_can_change_stockmovement")
	gapp.Delete("/stockmovement/:stockmovement_id", ctrls.DeleteStockMovement).Name("blue_inventory_can_delete_stockmovement")

	gapp.Post("/stockmovementstock/:stock_id/:stockmovement_id", ctrls.AddStockToStockMovement).Name("blue_inventory_can_add_stock")
	gapp.Delete("/stockmovementstock/:stock_id/:stockmovement_id", ctrls.DeleteStockFromStockMovement).Name("blue_inventory_can_delete_stock")
	gapp.Get("/stockmovementstock/:stockmovement_id", ctrls.GetStocksOfStockMovements).Name("blue_inventory_can_view_stock")
	gapp.Get("/stocknoncomplementstockmovement/:stockmovement_id", ctrls.GetAllStocksOfStockMovements).Name("blue_inventory_can_view_stockcomplement")
	gapp.Get("/stockcomplementstockmovement/:stockmovement_id", ctrls.GetStockComplementStockMovements).Name("blue_inventory_can_view_stockcomplement")

}
