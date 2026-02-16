package controllers

import (

	//"strconv"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	// "github.com/bushubdegefu/blue-bundle/observe"
)

var (
	groupSearchFields = []string{"name", "description", "active"}
)

// GetGroups function to get a Groups with pagination and searchFields
// @Summary Get Groups
// @Description Get Groups
// @Tags Groups
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Security Refresh
// @Param page query int true "page"
// @Param size query int true "page size"
// @Param name query string false "Search by name optional field string"
// @Param description query string false "Search by description optional field string"
// @Param active query string false "Search by active optional field string"
// @Success 200 {object} common.ResponsePagination[[]models.GroupGet]{data=[]models.GroupGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/group [get]
func (ctrl *BlueAdminController) GetGroups(contx fiber.Ctx) error {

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

	for _, field := range groupSearchFields {
		val := contx.Query(field) // Zero allocation if the field isn't there
		if val != "" {
			searchTerm[field] = val
		}

	}

	//common.FilterMapInPlace(searchTerm, groupSearchFields)

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	pagination.Validate()

	// 2. Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch groups from service
	totalCount, err := ctrl.Svc.GetGroups(contx.Context(), pagination, searchTerm, itemsPtr)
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

// GetGroupByID is a function to get a Groups by ID
// @Summary Get Group by ID
// @Description Get group by ID
// @Tags Groups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200 {object} common.ResponseHTTP[models.GroupGet]{data=models.GroupGet}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/group/{group_id} [get]
func (ctrl *BlueAdminController) GetGroupByID(contx fiber.Ctx) error {

	//  parsing Query Prameters
	id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	var item models.Group

	// Fetch group from service
	err := ctrl.Svc.GetOneGroup(contx.Context(), id, &item)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.GroupGetItemPool.Get()
	defer models.GroupGetItemPool.Put(poolItem)

	// 5. Copy from Stack -> Pooled Item
	item.CopyTo(poolItem)

	resp.Success = true
	resp.Message = "Success"
	resp.Data = poolItem
	return common.SendJSON(contx, fiber.StatusOK, resp)

}

// Add Group to data
// @Summary Add a new Group
// @Description Add Group
// @Tags Groups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group body models.GroupPost true "Add Group"
// @Success 200 {object} common.ResponseHTTP[models.GroupPost]{data=models.GroupPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/group [post]
func (ctrl *BlueAdminController) PostGroup(contx fiber.Ctx) error {

	// Borrow request model from pool
	posted_group := models.GroupPostItemPool.Get()
	defer models.GroupPostItemPool.Put(posted_group)
	posted_group.Reset() // Clear previous data

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	//first parse request data
	if err := contx.Bind().Body(posted_group); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)
	if err := validator.Struct(posted_group); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.GroupPool.Get()
	defer models.GroupPool.Put(poolItem)

	// post group from service
	err := ctrl.Svc.CreateGroup(contx.Context(), posted_group, poolItem)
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

// Patch Group to data
// @Summary Patch Group
// @Description Patch Group
// @Tags Groups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group body models.GroupPatch true "Patch Group"
// @Param group_id path string true "Group ID"
// @Success 200 {object} common.ResponseHTTP[models.GroupGet]{data=models.GroupPatch}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/group/{group_id} [patch]
func (ctrl *BlueAdminController) PatchGroup(contx fiber.Ctx) error {

	// Borrow patch model from pool
	patch_group := models.GroupPatchItemPool.Get()
	defer models.GroupPatchItemPool.Put(patch_group)
	patch_group.Reset()

	//getting object_id from path param
	// validate path params
	id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// validate data struct
	if err := contx.Bind().Body(patch_group); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// then validate structure
	validator := getValidator()
	defer putValidator(validator)

	if err := validator.Struct(patch_group); err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	// 2. Borrow the single UserGet item for the JSON data
	poolItem := models.GroupPool.Get()
	defer models.GroupPool.Put(poolItem)

	// patch group from service
	err := ctrl.Svc.UpdateGroup(contx.Context(), patch_group, id, poolItem)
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

// DeleteGroups function removes a group by ID
// @Summary Remove Group by ID
// @Description Remove group by ID
// @Tags Groups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Success 200 {object} common.ResponseHTTP[any]{}
// @Failure 404 {object} common.ResponseHTTP[any]{}
// @Failure 503 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/group/{group_id} [delete]
func (ctrl *BlueAdminController) DeleteGroup(contx fiber.Ctx) error {

	// validate path params
	id := contx.Params("group_id")

	// initalize sync pool
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// delete group from service
	err := ctrl.Svc.DeleteGroup(contx.Context(), id)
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
