package router

import (
	"zesty/logger"
	"zesty/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	// 添加中间件
	r.Use(middleware.GinLogger(logger.L()), gin.Recovery())

	// 注册
	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "pong",
			})
			return
		})
	}

	return r
}
