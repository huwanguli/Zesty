package controller

import (
	"errors"
	"zesty/dao/mysql"
	"zesty/logger"
	"zesty/logic"
	"zesty/model"

	"github.com/gin-gonic/gin"
)

// AddSuiteHandler 添加用例集
// @Summary 添加一条测试用例集接口
// @Description 添加一条测试用例集的接口，用户可以通过该接口添加一个测试用例集
// @Tags Suite相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户令牌"
// @Param  AddCaseParam body ApiParamSuite true "相关参数"
// @Success 200 {object} _ResponseUsually
// @Router /suite [post]
func AddSuiteHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	p := new(model.ParamSuite)
	if err := c.ShouldBindJSON(p); err != nil {
		logger.L().Error("AddSuiteHandler ShouldBindJSON err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	userID, err := getCurrentUserID(c)
	if err != nil {
		logger.L().Error("AddSuiteHandler getCurrentUserID err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	}
	p.UserID = userID

	// 2.业务处理
	if err := logic.AddSuite(p); err != nil {
		if errors.Is(err, mysql.ErrorSuiteExist) {
			ResponseError(c, CodeSuiteExists)
			return
		}
		logger.L().Error("logic AddSuite err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, nil)
}

// GetSuiteListHandler 查看所有测试用例集
// @Summary 查看所有测试用例集
// @Description 查看所有用例集的接口
// @Tags Suite相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string false "Bearer 用户令牌"
// @Param  page query int false "相关参数"
// @Param  size query int false "相关参数"
// @Success 200 {object} _ResponseSuiteList
// @Router /suites [GET]
func GetSuiteListHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	page, size := getPageInfo(c)
	// 获取参数
	userID, role, err := getCurrentUserIDAndRole(c)
	if errors.Is(err, ErrorUserNotLogin) {
		logger.L().Error("GetSuiteListHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	} else if err != nil {
		logger.L().Error("GetSuiteListHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	data, err := logic.GetSuiteList(page, size, role, userID)
	if err != nil {
		logger.L().Error("logic GetCaseList err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, data)
}
