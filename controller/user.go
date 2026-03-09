package controller

import (
	"errors"
	"fmt"
	"zesty/dao/mysql"
	"zesty/logger"
	"zesty/logic"
	"zesty/model"

	"github.com/gin-gonic/gin"
)

// RegisterHandler 注册接口
// @Summary 账号注册接口
// @Description 账号注册的接口，用户可以通过该接口注册账号
// @Tags User相关接口
// @Accept application/json
// @Produce application/json
// @Param  registerParam body model.ParamRegister true "相关参数"
// @Success 200 {object} _ResponseUsually
// @Router /register [post]
func RegisterHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	p := new(model.ParamRegister)
	// 参数错误, 处理错误并返回响应
	if err := c.ShouldBindJSON(p); err != nil {
		logger.L().Error("RegisterHandler with invalid param", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 若密码不一致则返回错误响应
	if p.Password != p.RePassword {
		logger.L().Error("RegisterHandler with not same password", "error", "两次输入的密码不一致")
		ResponseError(c, CodeNotSamePassword)
		return
	}

	// 2.业务处理
	if err := logic.Register(p); err != nil {
		logger.L().Error("logic Register Error ", "error", err)
		if errors.Is(err, mysql.ErrorUserExist) {
			ResponseError(c, CodeUserExists)
			return
		}

		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, nil)
}

// LoginHandler 登录接口
// @Summary 账号登录接口
// @Description 账号登录的接口，用户可以通过该接口登录账号
// @Tags User相关接口
// @Accept application/json
// @Produce application/json
// @Param  registerParam body model.ParamLogin true "相关参数"
// @Success 200 {object} _ResponseLogin
// @Router /login [post]
func LoginHandler(c *gin.Context) {
	// 1.获取参数以及参数校验
	p := new(model.ParamLogin)
	// 参数错误, 处理错误并返回响应
	if err := c.ShouldBindJSON(p); err != nil {
		logger.L().Error("LoginHandler with invalid param", "error", err)
		ResponseError(c, CodeInvalidParam)
		return
	}
	user, err := logic.Login(p)
	if err != nil {
		logger.L().Error("logic Login Error ", "error", err)
		if errors.Is(err, mysql.ErrorUserNotExist) {
			ResponseError(c, CodeUserNotExists)
			return
		} else if errors.Is(err, mysql.ErrorInvalidPassword) {
			ResponseError(c, CodeInvalidPassword)
			return
		}
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, gin.H{
		"user_id":   fmt.Sprintf("%d", user.UserID),
		"user_name": user.Username,
		"token":     user.Token,
		"role":      user.Role,
	})
}
