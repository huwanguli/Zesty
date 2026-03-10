package controller

import (
	"errors"
	"zesty/dao/mysql"
	"zesty/logger"
	"zesty/logic"
	"zesty/model"

	"github.com/gin-gonic/gin"
)

// AddCaseHandler 添加用例
// @Summary 添加一条测试用例接口
// @Description 添加一条测试用例的接口，用户可以通过该接口添加一条测试用例
// @Tags Case相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string false "Bearer 用户令牌"
// @Param  AddCaseParam body ApiParamCase true "相关参数"
// @Success 200 {object} _ResponseUsually
// @Router /case [post]
func AddCaseHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	p := new(model.ParamCase)
	if err := c.ShouldBindJSON(p); err != nil {
		logger.L().Error("AddCaseHandler ShouldBindJSON err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	userID, err := getCurrentUserID(c)
	if err != nil {
		logger.L().Error("AddCaseHandler getCurrentUserID err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	}
	p.UserID = userID
	if p.Priority == "" {
		p.Priority = PriorityP2
	}
	// 2.业务处理
	if err := logic.AddCase(p); err != nil {
		logger.L().Error("logic AddCase err:", "error", err)
		if errors.Is(err, mysql.ErrorCaseExist) {
			ResponseError(c, CodeCaseExists)
			return
		}
		ResponseError(c, CodeServerBusy)
		return

	}
	// 3.返回响应
	ResponseSuccess(c, nil)
}

// GetCaseListHandler 查看所有测试用例
// @Summary 查看所有测试用例
// @Description 查看所有用例的接口
// @Tags Case相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string false "Bearer 用户令牌"
// @Param  page query int false "相关参数"
// @Param  size query int false "相关参数"
// @Success 200 {object} _ResponseCaseList
// @Router /cases [GET]
func GetCaseListHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	page, size := getPageInfo(c)
	// 获取参数
	userID, role, err := getCurrentUserIDAndRole(c)
	if errors.Is(err, ErrorUserNotLogin) {
		logger.L().Error("GetCaseListHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	} else if err != nil {
		logger.L().Error("GetCaseListHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	data, err := logic.GetCaseList(page, size, role, userID)
	if err != nil {
		logger.L().Error("logic GetCaseList err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, data)
}

// GetCaseDetailHandler 查看单条测试用例
// @Summary 查看单条测试用例
// @Description 查看单条用例的接口
// @Tags Case相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户令牌"
// @Param  caseID path string true "相关参数"
// @Success 200 {object} _ResponseCaseList
// @Router /cases/{id} [GET]
func GetCaseDetailHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	caseID, err := getCurrentRouteCaseID(c)
	if err != nil {
		logger.L().Error("GetCaseDetailHandler getCurrentRouteCaseID err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 获取参数
	userID, role, err := getCurrentUserIDAndRole(c)
	if errors.Is(err, ErrorUserNotLogin) {
		logger.L().Error("GetCaseDetailHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	} else if err != nil {
		logger.L().Error("GetCaseDetailHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	data, err := logic.GetCaseDetailByCaseID(caseID, role, userID)
	if errors.Is(err, mysql.ErrorCaseNotExist) {
		logger.L().Error("logic GetCaseDetail err:", "error", err)
		ResponseError(c, CodeCaseNotExists)
		return
	} else if errors.Is(err, mysql.ErrorNoPermission) {
		logger.L().Error("logic GetCaseDetail err:", "error", err)
		ResponseError(c, CodeNoPermission)
		return
	} else if err != nil {
		logger.L().Error("logic GetCaseDetail err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, data)
}

// UpdateCaseHandler 修改单条测试用例
// @Summary 修改单条测试用例
// @Description 修改单条用例的接口
// @Tags Case相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户令牌"
// @Param  caseID path string true "相关参数"
// @Param  updateFields body ApiParamCase true "相关参数"
// @Success 200 {object} _ResponseCaseList
// @Router /cases/{id} [PATCH]
func UpdateCaseHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	updateFields := make(map[string]any)

	if err := c.ShouldBindJSON(&updateFields); err != nil {
		logger.L().Error("UpdateCaseHandler ShouldBindJSON err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	if len(updateFields) == 0 {
		logger.L().Error("UpdateCaseHandler with empty updateFields")
		ResponseError(c, CodeInvalidParam)
		return
	}
	caseID, err := getCurrentRouteCaseID(c)
	if err != nil {
		logger.L().Error("UpdateCaseHandler getCurrentRouteCaseID err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 获取参数
	userID, role, err := getCurrentUserIDAndRole(c)
	if errors.Is(err, ErrorUserNotLogin) {
		logger.L().Error("UpdateCaseHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	} else if err != nil {
		logger.L().Error("UpdateCaseHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 2.业务处理
	data, err := logic.UpdateCase(caseID, role, userID, updateFields)
	if errors.Is(err, mysql.ErrorCaseNotExist) {
		logger.L().Error("logic UpdateCase err:", "error", err)
		ResponseError(c, CodeCaseNotExists)
		return
	} else if errors.Is(err, mysql.ErrorNoPermission) {
		logger.L().Error("logic UpdateCase err:", "error", err)
		ResponseError(c, CodeNoPermission)
		return
	} else if errors.Is(err, logic.ErrorUpdateCaseFailed) {
		logger.L().Error("logic UpdateCase err:", "error", err)
		ResponseError(c, CodeUpdateCaseFailed)
		return
	} else if err != nil {
		logger.L().Error("logic UpdateCase err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, data)
}

// DeleteCaseHandler 删除单条测试用例
// @Summary 删除单条测试用例
// @Description 删除单条用例的接口
// @Tags Case相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer 用户令牌"
// @Param  caseID path string true "相关参数"
// @Success 200 {object} _ResponseUsually
// @Router /cases/{id} [DELETE] 修改单条测试用例
func DeleteCaseHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	caseID, err := getCurrentRouteCaseID(c)
	if err != nil {
		logger.L().Error("DeleteCaseHandler getCurrentRouteCaseID err:", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 获取参数
	userID, role, err := getCurrentUserIDAndRole(c)
	if errors.Is(err, ErrorUserNotLogin) {
		logger.L().Error("DeleteCaseHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeNeedLogin)
		return
	} else if err != nil {
		logger.L().Error("DeleteCaseHandler getCurrentUserIDAndRole err:", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}
	// 2.业务处理
	err = logic.DeleteCase(caseID, role, userID)
	if errors.Is(err, mysql.ErrorCaseNotExist) {
		logger.L().Error("logic DeleteCase err:", "error", err)
		ResponseError(c, CodeCaseNotExists)
		return
	} else if errors.Is(err, mysql.ErrorNoPermission) {
		logger.L().Error("logic DeleteCase err:", "error", err)
		ResponseError(c, CodeNoPermission)
		return
	} else if err != nil {
		logger.L().Error("logic DeleteCase err:", "error", err)
		ResponseError(c, CodeDeleteCaseFailed)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, nil)
}
