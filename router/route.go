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
		// 用户注册和登录接口
		v1.POST("register", controller.RegisterHandler)
		v1.POST("login", controller.LoginHandler)

		v1.Use(middleware.JWTAuthMiddleware())
		{
			// 添加一条测试用例
			v1.POST("case", controller.AddCaseHandler)
			// 查看所有测试用例 (query page size )
			v1.GET("cases", controller.GetCaseListHandler)
			// 查看单条测试用例 (path id)
			v1.GET("case/:id", controller.GetCaseDetailHandler)
			// 修改单条测试用例 (path id)
			v1.PATCH("case/:id", controller.UpdateCaseHandler)
			// 删除单条测试用例 (path id)
			v1.DELETE("case/:id", controller.DeleteCaseHandler)

			// 新建一个测试集
			v1.POST("suite", controller.AddSuiteHandler)
			// 查看所有测试集 (query page size)
			v1.GET("suites", controller.GetSuiteListHandler)
			// TODO 查看单条测试集 (path id)
			//v1.GET("suite/:id", controller.GetSuiteDetailHandler)
			// TODO 修改单条测试集 (path id)
			//v1.PATCH("suite/:id", controller.UpdateSuiteHandler)
			// TODO 删除单条测试集 (path id)
			//v1.DELETE("suite/:id", controller.DeleteSuiteHandler)

			// 创建一条任务
			v1.POST("task", controller.AddTaskHandler)

		}

	}
	r.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))

	return r
}
