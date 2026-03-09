package router

import (
	"zesty/controller"
	_ "zesty/docs"
	"zesty/logger"
	"zesty/middleware"

	swaggerFiles "github.com/swaggo/files"
	gs "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	// 添加中间件
	r.Use(middleware.GinLogger(logger.L()), gin.Recovery())

	// 注册
	v1 := r.Group("/api/v1")
	{
		r.POST("/api/v1/register", controller.RegisterHandler)
		r.POST("/api/v1/login", controller.LoginHandler)
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "pong",
			})
			return
		})
	}
	r.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))

	return r
}
