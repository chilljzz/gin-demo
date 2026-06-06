package middleware

import (
	"fmt"
	"gin-demo/myerror"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		roleValue, exist := ctx.Get("role")
		if !exist {
			ctx.Error(myerror.New(403, "no permission"))
			ctx.Abort()
			return
		}
		role, ok := roleValue.(string)
		if !ok {
			ctx.Error(myerror.New(403, "user info error"))
			ctx.Abort()
			return
		}
		fmt.Println("当前角色:", role)
		if role != "admin" {
			ctx.Error(myerror.New(403, "no permission"))
			ctx.Abort()
			return
		}

		ctx.Next()

	}
}
