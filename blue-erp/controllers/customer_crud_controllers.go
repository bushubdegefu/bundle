package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	customerSearchFields = []string{"name", "email", "phone"}
)

// GetCustomers function to get a Customers with pagination and searchFields
// @Summary Get Customers
// @Description Get Customers
// @Tags Customers
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param email query string false "Search by email optional field string"
// @Param phone query string false "Search by phone optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.CustomerGet]{data=[]models.CustomerGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customer [get]
func (ctrl *BlueErpController) GetCustomers(contx fiber.Ctx) error {

	// Access the low-level fasthttp args
	args := contx.Request().URI().QueryArgs()
	//  parsing Query Prameters
	Page := 1
	if v, err := args.GetUint("page"); err == nil {
		Page = int(v)
	}

	Limit := 10
	if v, err := args.GetUint("size"); err == nil {
		Limit = int(v)
	}

	// initalize resp
	resp_err := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp_err)

	//  checking if query parameters  are correct
	if Page == 0 || Limit == 0 {
		resp_err.Message = "Not allowed Params"
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// Getting search fields
	searchTerm := common.GetSearchMap()
	defer common.PutSearchMap(searchTerm)

	for _, field := range customerSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, customerSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.CustomersPool.Get()
	defer models.CustomersPool.Put(itemsPtr)

	// Fetch customers from service
	totalCount, err := ctrl.Svc.GetCustomers(contx.Context(), pagination, searchTerm, itemsPtr)
	if err != nil {
		resp_err.Message = err.Error()
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// Send paginated response
	resp := common.GetResponsePagination()
	defer common.PutResponsePagination(resp)
	resp.Success = true
	resp.Message = "Success."
	resp.Items = *itemsPtr
	resp.Total = totalCount
	resp.Page = uint(Page)
	resp.Size = uint(Limit)

	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// GetCustomerByID is a function to get a Customers by ID
// @Summary Get Customer by ID
// @Description Get customer by ID
// @Tags Customers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param customer_id path string true "Customer ID"
// @Success 200 {object} common.ResponseHTTP[models.CustomerGet]{data=models.CustomerGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customer/{customer_id} [get]
func (ctrl *BlueErpController) GetCustomerByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Customer

	// Fetch customer from service
	err := ctrl.Svc.GetOneCustomer(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.CustomerGetItemPool.Get()
	defer models.CustomerGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Customer to data
// @Summary Add a new Customer
// @Description Add Customer
// @Tags Customers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param customer body models.CustomerPost true "Add Customer"
// @Success 200 {object} common.ResponseHTTP[models.CustomerPost]{data=models.CustomerPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customer [post]
func (ctrl *BlueErpController) PostCustomer(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_customer := models.CustomerPostItemPool.Get()
	defer models.CustomerPostItemPool.Put(posted_customer)
	posted_customer.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_customer); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_customer); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.CustomerPool.Get()
	defer models.CustomerPool.Put(poolItem)

	// post customer from service
	err := ctrl.Svc.CreateCustomer(contx.Context(), posted_customer, poolItem)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Patch Customer to data
// @Summary Patch Customer
// @Description Patch Customer
// @Tags Customers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param customer body models.CustomerPatch true "Patch Customer"
// @Param customer_id path string true "Customer ID"
// @Success 200 {object} common.ResponseHTTP[models.CustomerGet]{data=models.CustomerPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customer/{customer_id} [patch]
func (ctrl *BlueErpController) PatchCustomer(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_customer := models.CustomerPatchItemPool.Get()
	defer models.CustomerPatchItemPool.Put(patch_customer)
	patch_customer.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_customer); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_customer); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.CustomerPool.Get()
	defer models.CustomerPool.Put(poolItem)

	// patch customer from service
	err := ctrl.Svc.UpdateCustomer(contx.Context(), patch_customer, id, poolItem)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// DeleteCustomers function removes a customer by ID
// @Summary Remove Customer by ID
// @Description Remove customer by ID
// @Tags Customers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param customer_id path string true "Customer ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customer/{customer_id} [delete]
func (ctrl *BlueErpController) DeleteCustomer(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("customer_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete customer from service
	err := ctrl.Svc.DeleteCustomer(contx.Context(), id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Success = true
	resp.Message = "Success"
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}
