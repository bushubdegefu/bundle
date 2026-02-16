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
// Add Group to User
// @Summary Add User to Group
// @Description Add Group User
// @Tags UserGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usergroup/{group_id}/{user_id} [post]
func (ctrl *BlueAdminController) AddGroupToUser(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddUserToGroup(contx.Context(), user_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added Group to  User."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete Group from User
// @Summary Delete Group
// @Description Delete Group User
// @Tags UserGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param group_id path string true "Group ID"
// @Param user_id path string true "User ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.UserPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usergroup/{group_id}/{user_id} [delete]
func (ctrl *BlueAdminController) DeleteGroupFromUser(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing GroupFromUser
	err := ctrl.Svc.RemoveUserFromGroup(contx.Context(), user_id, group_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing Group to  User."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Groups of User
// @Summary Get User to Group
// @Description Get Group User
// @Tags UserGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.GroupGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usergroup/{user_id} [get]
func (ctrl *BlueAdminController) GetGroupsOfUsers(contx fiber.Ctx) error {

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
	user_id := contx.Params("user_id")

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
	totalCount, err := ctrl.Svc.GetUserGroups(contx.Context(), user_id, pagination, itemsPtr)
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

// Get Groups of User Not Complement
// @Summary Get User to Group Complement
// @Description Get Group User Complement
// @Tags UserGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupnoncomplementuser/{user_id} [get]
func (ctrl *BlueAdminController) GetAllGroupsOfUsers(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch users relations from service
	err := ctrl.Svc.GetAllGroupsForUser(contx.Context(), user_id, itemsPtr)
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

// Get Groups of User Complement
// @Summary Get User to Group Not Complement
// @Description Get Group User Not Complement
// @Tags UserGroups
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.GroupGet}
// @Param user_id path string true "User ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupcomplementuser/{user_id} [get]
func (ctrl *BlueAdminController) GetGroupComplementUsers(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.GroupsPool.Get()
	defer models.GroupsPool.Put(itemsPtr)

	// Fetch users from service
	err := ctrl.Svc.GetAllGroupsuserDoesNotHave(contx.Context(), user_id, itemsPtr)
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
