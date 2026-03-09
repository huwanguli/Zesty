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
// @Param  registerParam body model.ParamCase true "相关参数"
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
