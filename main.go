package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"zesty/dao/mysql"
	"zesty/dao/redis"
	"zesty/logger"
	"zesty/rabbitmq"
	"zesty/router"
	"zesty/settings"

	"go.uber.org/zap"
)

// @title zesty API
// @version 1.0
// @description zesty 是一个基于Go语言开发的分布式测试平台，旨在提供一个高效、可靠的测试环境，支持多种测试类型和丰富的功能特性，帮助开发者和测试人员更好地进行软件测试和质量保障。
// @termsOfService http://swagger.io/terms/

// @contact.name Kanon

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /api/v1

func main() {
	// 1. 加载配置文件
	if err := settings.Init(); err != nil {
		logger.L().Error("init settings failed", "error", err)
		return
	}
	// 2.初始化日志
	if err := logger.Init(settings.Conf.LoggerConfig); err != nil {
		logger.L().Error("init logger failed", "error", err)
		return
	}
	logger.L().Info("init logger success")
	// 3.初始化MySQL连接
	if err := mysql.Init(settings.Conf.MySQLConfig); err != nil {
		logger.L().Error("init mysql failed", "error", err)
		return
	}
	logger.L().Info("init mysql success")
	defer mysql.Close()
	// 4.初始化redis连接
	if err := redis.Init(settings.Conf.RedisConfig); err != nil {
		logger.L().Error("init redis failed", "error", err)
		return
	}
	logger.L().Info("init redis success")
	defer redis.Close()

	// 初始化 RabbitMQ 连接
	if err := rabbitmq.Init(settings.Conf.RabbitMQConfig); err != nil {
		logger.L().Error("init RabbitMQ failed", "error", err)
		return
	}
	logger.L().Info("init RabbitMQ success")
	defer rabbitmq.Close()
	
	// 5. 初始化路由
	r := router.SetupRouter()
	//6.启动服务
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", settings.Conf.Port),
		Handler: r,
	}
	//优雅关机的实现
	//启动一个goroutine 防止阻塞后续的优雅关机逻辑
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.L().Error("Listen failed", "error", err)
		}
	}()
	fmt.Printf("Server running on 127.0.0.1:%d\n", settings.Conf.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	zap.L().Info("Shutdown Server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown", zap.Error(err))
	}
}
