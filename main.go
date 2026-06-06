package main

import (
	"gin-demo/config"
	"gin-demo/router"
)

// @title gin-demo API
// @version 1.0
// @description 这是 gin-demo 项目的接口文档，用于生成 curl、测试接口和接入 AI Agent。
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	config.InitDB()
	r := router.SetupRouter()

	r.Run(":8080")
}
