package controller

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	CtxUserIDKey = "userID"
	CtxRoleKey   = "role"
)

var (
	ErrorUserNotLogin = errors.New("用户未登录")
	ErrorInvalidID    = errors.New("无效的 ID")
)

// 获取当前登录用户 ID
func getCurrentUserID(c *gin.Context) (userID int, err error) {
	uid, ok := c.Get(CtxUserIDKey)
	if !ok {
		err = ErrorUserNotLogin
		return
	}
	userID, ok = uid.(int)
	if !ok {
		err = ErrorInvalidID
		return
	}
	return
}

// 获取当前登录用户权限
func getCurrentUserRole(c *gin.Context) (string, error) {
	val, ok := c.Get(CtxRoleKey)
	if !ok {
		return "", ErrorUserNotLogin
	}
	role, ok := val.(string)
	if !ok {
		return "", ErrorInvalidID
	}
	return role, nil
}

func getCurrentUserIDAndRole(c *gin.Context) (userID int, role string, err error) {
	userID, err = getCurrentUserID(c)
	if err != nil {
		return
	}
	role, err = getCurrentUserRole(c)
	if err != nil {
		return
	}
	return
}

// 获取页码配置
func getPageInfo(c *gin.Context) (int64, int64) {
	pageStr := c.Query("page")
	sizeStr := c.Query("size")
	var (
		page int64
		size int64
		err  error
	)
	page, err = strconv.ParseInt(pageStr, 10, 64)
	if err != nil {
		page = 1
	}
	size, err = strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		size = 10
	}
	return page, size
}

// 获取动态路由 ID 参数
func getCurrentRouteID(c *gin.Context) (routeID int64, err error) {
	idStr := c.Param("id")
	routeID, err = strconv.ParseInt(idStr, 10, 64)
	return
}

// 获取动态路由 caseID 参数
func getCurrentRouteCaseID(c *gin.Context) (caseID string, err error) {
	caseID = c.Param("id")
	if caseID == "" {
		err = ErrorInvalidID
	}
	return
}
