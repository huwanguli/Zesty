package controller

import (
	"zesty/logger"
	"zesty/logic"
	"zesty/model"

	"github.com/gin-gonic/gin"
)

func AddTaskHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	p := new(model.ParamTask)
	if err := c.ShouldBindJSON(p); err != nil {
		logger.L().Error("AddTaskHandler: ", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 查看是否是 Suite
	if p.IsSuite && len(p.Suite) == 0 {
		logger.L().Error("AddTaskHandler: ", "error", "is_suite is true but suite is empty")
		ResponseError(c, CodeInvalidParam)
		return
	} else if !p.IsSuite && len(p.Cases) == 0 {
		logger.L().Error("AddTaskHandler: ", "error", "is_suite is false but cases is empty")
		ResponseError(c, CodeInvalidParam)
		return
	}

	userID, err := getCurrentUserID(c)
	if err != nil {
		logger.L().Error("AddTaskHandler: ", "error", err)
		ResponseError(c, CodeInvalidToken)
		return
	}
	p.UserID = userID

	// 业务处理
	if err := logic.AddTask(p); err != nil {
		logger.L().Error("AddTaskHandler: ", "error", err)
		ResponseError(c, CodeServerBusy)
		return
	}

	// 返回响应
	ResponseSuccess(c, nil)
}
