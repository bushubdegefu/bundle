package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Invoice
// ##########################################################
// Add Invoice to Customer
// @Summary Add Customer to Invoice
// @Description Add Invoice Customer
// @Tags CustomerInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Param customer_id path string true "Customer ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customerinvoice/{invoice_id}/{customer_id} [post]
func (ctrl *BlueErpController) AddInvoiceToCustomer(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// validate path params
	customer_id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddCustomerToInvoice(contx.Context(), customer_id, invoice_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Invoice to  Customer."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Invoice from Customer
// @Summary Delete Invoice
// @Description Delete Invoice Customer
// @Tags CustomerInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param invoice_id path string true "Invoice ID"
// @Param customer_id path string true "Customer ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.CustomerPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customerinvoice/{invoice_id}/{customer_id} [delete]
func (ctrl *BlueErpController) DeleteInvoiceFromCustomer(contx fiber.Ctx) error {

	// validate path params
	invoice_id := contx.Params("invoice_id")

	// validate path params
	customer_id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing InvoiceFromCustomer
	err := ctrl.Svc.RemoveCustomerFromInvoice(contx.Context(), customer_id, invoice_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Invoice to  Customer."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Invoices of Customer
// @Summary Get Customer to Invoice
// @Description Get Invoice Customer
// @Tags CustomerInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.InvoiceGet}
// @Param customer_id path string true "Customer ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/customerinvoice/{customer_id} [get]
func (ctrl *BlueErpController) GetInvoicesOfCustomers(contx fiber.Ctx) error {

	// initalize resp
	resp_err := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp_err)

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

	//  checking if query parameters  are correct
	if Page == 0 || Limit == 0 {
		resp_err.Message = "Not Allowed Params"
		resp_err.Success = false
		resp_err.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp_err)
	}

	// validate path params
	customer_id := contx.Params("customer_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetCustomerInvoices(contx.Context(), customer_id, pagination, itemsPtr)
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
	resp.Items = itemsPtr
	resp.Total = totalCount
	resp.Page = uint(Page)
	resp.Size = uint(Limit)

	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// #########################
// No Pagination Services###
// #########################

// Get Invoices of Customer Not Complement
// @Summary Get Customer to Invoice Complement
// @Description Get Invoice Customer Complement
// @Tags CustomerInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.InvoiceGet}
// @Param customer_id path string true "Customer ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicenoncomplementcustomer/{customer_id} [get]
func (ctrl *BlueErpController) GetAllInvoicesOfCustomers(contx fiber.Ctx) error {

	// validate path params
	customer_id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// Fetch customers relations from service
	err := ctrl.Svc.GetAllInvoicesForCustomer(contx.Context(), customer_id, itemsPtr)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// return value if transaction is sucessfull
	resp.Success = true
	resp.Message = "Success"
	resp.Data = itemsPtr
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Invoices of Customer Complement
// @Summary Get Customer to Invoice Not Complement
// @Description Get Invoice Customer Not Complement
// @Tags CustomerInvoices
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.InvoiceGet}
// @Param customer_id path string true "Customer ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_erp/invoicecomplementcustomer/{customer_id} [get]
func (ctrl *BlueErpController) GetInvoiceComplementCustomers(contx fiber.Ctx) error {

	// validate path params
	customer_id := contx.Params("customer_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.InvoicesPool.Get()
	defer models.InvoicesPool.Put(itemsPtr)

	// Fetch customers from service
	err := ctrl.Svc.GetAllInvoicescustomerDoesNotHave(contx.Context(), customer_id, itemsPtr)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// return value if transaction is sucessfull
	resp.Success = true
	resp.Message = "Success"
	resp.Data = itemsPtr
	return common.SendJSON(contx, fiber.StatusOK, resp)
}
