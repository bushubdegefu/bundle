package controllers

import (
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/gofiber/fiber/v3"
	//"github.com/bushubdegefu/blue-bundle/observe"
)

// ##########################################################
// ##########  Relationship  Services to User
// ##########################################################
// Add User to Group
// @Summary Add Group to User
// @Description Add User Group
// @Tags GroupUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupuser/{user_id}/{group_id} [post]
func (ctrl *BlueAdminController) AddUserToGroup(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	err := ctrl.Svc.AddGroupToUser(contx.Context(), group_id, user_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Added User to  Group."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Delete User from Group
// @Summary Delete User
// @Description Delete User Group
// @Tags GroupUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param group_id path string true "Group ID"
// @Success 200 {object} common.ResponseHTTP[any]{data=models.GroupPost}
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Failure 500 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupuser/{user_id}/{group_id} [delete]
func (ctrl *BlueAdminController) DeleteUserFromGroup(contx fiber.Ctx) error {

	// validate path params
	user_id := contx.Params("user_id")

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// removing UserFromGroup
	err := ctrl.Svc.RemoveGroupFromUser(contx.Context(), group_id, user_id)
	if err != nil {
		resp.Message = err.Error()
		resp.Success = false
		resp.Data = nil
		return common.SendJSON(contx, fiber.StatusInternalServerError, resp)
	}

	resp.Message = "Success Removing User to  Group."
	resp.Success = true
	resp.Data = nil
	return common.SendJSON(contx, fiber.StatusOK, resp)
}

// Get Users of Group
// @Summary Get Group to User
// @Description Get User Group
// @Tags GroupUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param page query int true "page"
// @Param size query int true "page size"
// @Success 200 {object} common.ResponsePagination[any]{data=[]models.UserGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/groupuser/{group_id} [get]
func (ctrl *BlueAdminController) GetUsersOfGroups(contx fiber.Ctx) error {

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
	group_id := contx.Params("group_id")

	// Prepare pagination model
	pagination := models.Pagination{
		Page: Page,
		Size: Limit,
	}

	// validate pagination
	pagination.Validate()

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// get relation items
	totalCount, err := ctrl.Svc.GetGroupUsers(contx.Context(), group_id, pagination, itemsPtr)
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

// Get Users of Group Not Complement
// @Summary Get Group to User Complement
// @Description Get User Group Complement
// @Tags GroupUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.UserGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usernoncomplementgroup/{group_id} [get]
func (ctrl *BlueAdminController) GetAllUsersOfGroups(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// Fetch groups relations from service
	err := ctrl.Svc.GetAllUsersForGroup(contx.Context(), group_id, itemsPtr)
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

// Get Users of Group Complement
// @Summary Get Group to User Not Complement
// @Description Get User Group Not Complement
// @Tags GroupUsers
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} common.ResponseHTTP[any]{data=[]models.UserGet}
// @Param group_id path string true "Group ID"
// @Failure 400 {object} common.ResponseHTTP[any]{}
// @Router /blue_admin/usercomplementgroup/{group_id} [get]
func (ctrl *BlueAdminController) GetUserComplementGroups(contx fiber.Ctx) error {

	// validate path params
	group_id := contx.Params("group_id")

	// initalize resp
	resp := common.GetResponseHTTP()
	defer common.PutResponseHTTP(resp)

	// Ensure it goes back to the pool at the end of the request
	itemsPtr := models.UsersPool.Get()
	defer models.UsersPool.Put(itemsPtr)

	// Fetch groups from service
	err := ctrl.Svc.GetAllUsersgroupDoesNotHave(contx.Context(), group_id, itemsPtr)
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
