package middleware

import (
	"strings"
	"zesty/controller"
	"zesty/logger"
	"zesty/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// JWTAuthMiddleware Gin 中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			logger.L().Error("Token为空")
			controller.ResponseError(c, controller.CodeNeedLogin)
			c.Abort()
			return
		}

		parts := strings.SplitN(token, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			logger.L().Error("Token解析错误", "error", err)
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set(controller.CtxUserIDKey, claims.UserID)
		c.Set(controller.CtxRoleKey, claims.Role)
		c.Next()
	}
}
