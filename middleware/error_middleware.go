package middleware

import (
	"gin-demo/myerror"
	"gin-demo/resopnse"

	"github.com/gin-gonic/gin"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				resopnse.Fail(ctx, 5000, "server panic")
				ctx.Abort()
			}
		}()

		ctx.Next()
		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last().Err
			if appErr, ok := err.(*myerror.AppError); ok {
				resopnse.Fail(ctx, appErr.Code, appErr.Msg)
				return
			}
			resopnse.Fail(ctx, 5000, err.Error())
			return
		}

	}
}
