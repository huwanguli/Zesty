package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func GinLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 计算耗时
		latency := time.Since(startTime)

		// 构造请求日志字段
		logger.Info(
			"HTTP Request",
			"status", c.Writer.Status(), // 响应状态码
			"method", c.Request.Method, // 请求方法
			"path", path, // 请求路径
			"query", query, // 请求参数
			"ip", c.ClientIP(), // 客户端IP
			"latency", latency.String(), // 耗时
			"user_agent", c.Request.UserAgent(), // 用户代理
			"errors", c.Errors.ByType(gin.ErrorTypePrivate).String(), // 错误信息
		)
	}
}
