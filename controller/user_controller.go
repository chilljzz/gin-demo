package controller

import (
	"gin-demo/myerror"
	"gin-demo/request"
	"gin-demo/resopnse"
	"gin-demo/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req request.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	if err := service.Register(req); err != nil {
		c.Error(err)
		return
	}

	resopnse.Success(c, nil)

}

// Login 用户登录
// @Summary 用户登录
// @Description 用户使用用户名和密码登录，成功后返回 JWT token
// @Tags 用户
// @Accept json
// @Produce json
// @Param data body request.LoginRequset true "登录参数"
// @Success 200 {object} resopnse.Response
// @Router /login [post]
func Login(c *gin.Context) {
	var req request.LoginRequset
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}
	token, err := service.Login(req)
	if err != nil {
		c.Error(err)
	}
	resopnse.Success(c, gin.H{
		"token": token,
	})
}

func UpdataPassword(c *gin.Context) {
	var req request.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(myerror.New(4000, "parameter error"))
		return
	}
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.Error(myerror.New(401, "Not logged in"))
		return
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		c.Error(myerror.New(5006, "Parsing failed"))
		return
	}
	if err := service.UpdataPassword(userID, req); err != nil {
		c.Error(err)
		return
	}
	resopnse.Success(c, nil)
}

// UserList 用户列表分页
// @Summary 用户列表分页
// @Description 管理员分页查询用户列表
// @Tags 管理员
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码，默认 1"
// @Param page_size query int false "每页数量，默认 10，最大 100"
// @Success 200 {object} resopnse.Response
// @Router /users [get]
func UserList(c *gin.Context) {
	var req request.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.Error(myerror.New(4000, "parameter error"))
		return
	}
	data, err := service.ListUsers(req)
	if err != nil {
		c.Error(err)
		return
	}
	resopnse.Success(c, data)

}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 管理员根据用户 ID 删除用户，不能删除当前登录用户
// @Tags 管理员
// @Produce json
// @Security BearerAuth
// @Param id path int true "user id"
// @Success 200 {object} resopnse.Response
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context) {
	idstr := c.Param("id")
	id, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		c.Error(myerror.New(4000, "user id parameter error"))
	}
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.Error(myerror.New(401, "not logged in"))
		return
	}
	currentUserID, ok := userIDValue.(uint)
	if !ok {
		c.Error(myerror.New(5006, "user info parse fail"))
	}
	if err := service.DeleteUser(currentUserID, uint(id)); err != nil {
		c.Error(err)
		return
	}
	resopnse.Success(c, nil)
}
