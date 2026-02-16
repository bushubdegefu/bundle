package controllers

import (
	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	jwtsaltSearchFields = []string{}
)

// GetJwtSalts function to get a JwtSalts with pagination and searchFields
// @Summary Get JwtSalts
// @Description Get JwtSalts
// @Tags JwtSalts
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[[]models.JwtSaltGet]{data=[]models.JwtSaltGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/jwtsalt [get]
func (ctrl *BlueAdminController) GetJwtSalts(contx fiber.Ctx) error {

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

	for _, field := range jwtsaltSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, jwtsaltSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.JwtSaltsPool.Get()
	defer models.JwtSaltsPool.Put(itemsPtr)

	// Fetch jwtsalts from service
	totalCount, err := ctrl.Svc.GetJwtSalts(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetJwtSaltByID is a function to get a JwtSalts by ID
// @Summary Get JwtSalt by ID
// @Description Get jwtsalt by ID
// @Tags JwtSalts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param jwtsalt_id path string true "JwtSalt ID"
// @Success 200 {object} common.ResponseHTTP[models.JwtSaltGet]{data=models.JwtSaltGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/jwtsalt/{jwtsalt_id} [get]
func (ctrl *BlueAdminController) GetJwtSaltByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("jwtsalt_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.JwtSalt

	// Fetch jwtsalt from service
	err := ctrl.Svc.GetOneJwtSalt(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JwtSaltGetItemPool.Get()
	defer models.JwtSaltGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add JwtSalt to data
// @Summary Add a new JwtSalt
// @Description Add JwtSalt
// @Tags JwtSalts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param jwtsalt body models.JwtSaltPost true "Add JwtSalt"
// @Success 200 {object} common.ResponseHTTP[models.JwtSaltPost]{data=models.JwtSaltPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/jwtsalt [post]
func (ctrl *BlueAdminController) PostJwtSalt(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_jwtsalt := models.JwtSaltPostItemPool.Get()
	defer models.JwtSaltPostItemPool.Put(posted_jwtsalt)
	posted_jwtsalt.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_jwtsalt); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_jwtsalt); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JwtSaltPool.Get()
	defer models.JwtSaltPool.Put(poolItem)

	// post jwtsalt from service
	err := ctrl.Svc.CreateJwtSalt(contx.Context(), posted_jwtsalt, poolItem)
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

// Patch JwtSalt to data
// @Summary Patch JwtSalt
// @Description Patch JwtSalt
// @Tags JwtSalts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param jwtsalt body models.JwtSaltPatch true "Patch JwtSalt"
// @Param jwtsalt_id path string true "JwtSalt ID"
// @Success 200 {object} common.ResponseHTTP[models.JwtSaltGet]{data=models.JwtSaltPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/jwtsalt/{jwtsalt_id} [patch]
func (ctrl *BlueAdminController) PatchJwtSalt(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_jwtsalt := models.JwtSaltPatchItemPool.Get()
	defer models.JwtSaltPatchItemPool.Put(patch_jwtsalt)
	patch_jwtsalt.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("jwtsalt_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_jwtsalt); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_jwtsalt); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.JwtSaltPool.Get()
	defer models.JwtSaltPool.Put(poolItem)

	// patch jwtsalt from service
	err := ctrl.Svc.UpdateJwtSalt(contx.Context(), patch_jwtsalt, id, poolItem)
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

// DeleteJwtSalts function removes a jwtsalt by ID
// @Summary Remove JwtSalt by ID
// @Description Remove jwtsalt by ID
// @Tags JwtSalts
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param jwtsalt_id path string true "JwtSalt ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/jwtsalt/{jwtsalt_id} [delete]
func (ctrl *BlueAdminController) DeleteJwtSalt(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("jwtsalt_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete jwtsalt from service
	err := ctrl.Svc.DeleteJwtSalt(contx.Context(), id)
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
