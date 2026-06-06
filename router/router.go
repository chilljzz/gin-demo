package router

import (
	"gin-demo/controller"
	"gin-demo/middleware"

	_ "gin-demo/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorMiddleware())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := r.Group("api")
	{
		api.POST("/register", controller.Register)
		api.POST("/login", controller.Login)

	}
	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/profile", controller.Profile)
		auth.PATCH("/profile", controller.UpdataProfile)
		auth.PUT("/password", controller.UpdataPassword)

		admin := auth.Group("")
		admin.Use(middleware.AdminMiddleware())
		{
			admin.GET("/users", controller.UserList)
			admin.DELETE("/users/:id", controller.DeleteUser)
		}

	}
	return r
}
