package middleware

import (
	"gin-demo/myerror"
	"gin-demo/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		if authHeader == "" {
			ctx.Error(myerror.New(401, "token lose"))
			ctx.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.Error(myerror.New(401, "token error"))
			ctx.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			ctx.Error(myerror.New(401, "token invalid"))
			ctx.Abort()
			return
		}

		ctx.Set("userID", claims.UserID)
		ctx.Set("role", claims.Role)
		ctx.Next()

	}
}
