package controller

import (
	"gin-demo/myerror"
	"gin-demo/request"
	"gin-demo/resopnse"
	"gin-demo/service"

	"github.com/gin-gonic/gin"
)

// Profile 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 根据 JWT token 获取当前登录用户信息
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} resopnse.Response
// @Router /profile [get]
func Profile(c *gin.Context) {
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.Error(myerror.New(401, "Not logged in"))
		return
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		c.Error(myerror.New(5006, "Parsing failed"))
	}
	user, err := service.GetProfile(userID)

	if err != nil {
		c.Error(err)
		return
	}

	resopnse.Success(c, gin.H{
		"user_id":  user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
		"Avatar":   user.Avatar,
		"Bio ":     user.Bio,
	})
}

func UpdataProfile(c *gin.Context) {
	var req request.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(myerror.New(4000, "parameter error"))
		return
	}
	userIDvalue, exists := c.Get("userID")
	if !exists {
		c.Error(myerror.New(401, "Unverified"))
		return
	}
	userID, ok := userIDvalue.(uint)
	if !ok {
		c.Error(myerror.New(5006, "Parsing failed"))
		return
	}
	user, err := service.UpdataProfile(userID, req)
	if err != nil {
		c.Error(err)
		return
	}
	resopnse.Success(c, user)
}
