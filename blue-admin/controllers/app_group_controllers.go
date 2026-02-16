package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to Group
// ##########################################################
// Add Group to App
// @Summary Add App to Group
// @Description Add Group App
// @Tags AppGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param app_id path string true "App ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/appgroup/{group_id}/{app_id} [post]
func (ctrl *BlueAdminController) AddGroupToApp(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	app_id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddAppToGroup(contx.Context(), app_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Group to  App."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Group from App
// @Summary Delete Group
// @Description Delete Group App
// @Tags AppGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param app_id path string true "App ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.AppPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/appgroup/{group_id}/{app_id} [delete]
func (ctrl *BlueAdminController) DeleteGroupFromApp(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	app_id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing GroupFromApp
	err := ctrl.Svc.RemoveAppFromGroup(contx.Context(), app_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Group to  App."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Groups of App
// @Summary Get App to Group
// @Description Get Group App
// @Tags AppGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.GroupGet}
// @Param app_id path string true "App ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/appgroup/{app_id} [get]
func (ctrl *BlueAdminController) GetGroupsOfApps(contx fiber.Ctx) error {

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
	app_id := contx.Params("app_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetAppGroups(contx.Context(), app_id, pagination, itemsPtr)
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

// Get Groups of App Not Complement
// @Summary Get App to Group Complement
// @Description Get Group App Complement
// @Tags AppGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param app_id path string true "App ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupnoncomplementapp/{app_id} [get]
func (ctrl *BlueAdminController) GetAllGroupsOfApps(contx fiber.Ctx) error {

	// validate path params
	app_id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch apps relations from service
	err := ctrl.Svc.GetAllGroupsForApp(contx.Context(), app_id, itemsPtr)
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

// Get Groups of App Complement
// @Summary Get App to Group Not Complement
// @Description Get Group App Not Complement
// @Tags AppGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param app_id path string true "App ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupcomplementapp/{app_id} [get]
func (ctrl *BlueAdminController) GetGroupComplementApps(contx fiber.Ctx) error {

	// validate path params
	app_id := contx.Params("app_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch apps from service
	err := ctrl.Svc.GetAllGroupsappDoesNotHave(contx.Context(), app_id, itemsPtr)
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
