package controller

import "zesty/model"

// @Description: 定义API接口的请求参数和响应结果结构体 供 swagger 使用

type _ResponseUsually struct {
	Code    ResCode `json:"code"`
	Message string  `json:"msg"`
}

type _ResponseLogin struct {
	Code    ResCode                `json:"code"`
	Message string                 `json:"msg"`
	Data    []*model.ApiUserDetail `json:"data"`
}

type _ResponseCaseList struct {
	Code    ResCode                `json:"code"`
	Message string                 `json:"msg"`
	Data    []*model.ApiCaseDetail `json:"data"`
}

type ApiParamCase struct {
	// CaseID 用例ID，唯一标识一个测试用例,可自定义但不可重复
	CaseID   string `json:"case_id" binding:"required"`
	UserID   int    `json:"user_id" `
	CaseName string `json:"case_name" binding:"required"`
	// TestCategory 测试大类分类 如接口自动化/UI自动化/性能测试等
	TestCategory string `json:"test_category" binding:"required"`
	// CaseType     测试用例类型 如功能测试/冒烟测试/回归测试等
	CaseType string `json:"case_type" binding:"required"`
	// SuiteID       模块分类 如登录模块/订单模块等
	SuiteID string `json:"suite_id" binding:"required"`
	// Priority     优先级 如P0/P1/P2等
	Priority string `json:"priority"`
	// IsPublic     是否公开 0-私密 1-公开 默认 0
	IsPublic int `json:"is_public"`
	// CaseContent 用例内容，包含测试步骤、预期结果等信息，格式为JSON字符串
	CaseContent []byte `json:"case_content" binding:"required"`
}

type ApiParamSuite struct {
	SuiteID       string `json:"suite_id" binding:"required"`
	UserID        int    `json:"user_id" `
	SuiteName     string `json:"suite_name" binding:"required"`
	ParentSuiteID string `json:"parent_suite_id"`
	Description   string `json:"description"`
	IsPublic      int    `json:"is_public"`
}

type _ResponseSuiteList struct {
	Code    ResCode                 `json:"code"`
	Message string                  `json:"msg"`
	Data    []*model.ApiSuiteDetail `json:"data"`
}
