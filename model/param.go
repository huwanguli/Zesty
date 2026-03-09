package model

import "encoding/json"

// ParamRegister 注册所需参数
type ParamRegister struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	RePassword string `json:"re_password" binding:"required"`
	Role       string `json:"role"`
}

// ParamLogin 登录所需参数
type ParamLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ParamCase 创建用例所需参数
type ParamCase struct {
	// CaseID 用例ID，唯一标识一个测试用例,可自定义但不可重复
	CaseID   string `json:"case_id" binding:"required"`
	UserID   int    `json:"user_id" `
	CaseName string `json:"case_name" binding:"required"`
	// TestCategory 测试大类分类 如接口自动化/UI自动化/性能测试等
	TestCategory string `json:"test_category" binding:"required"`
	// CaseType     测试用例类型 如功能测试/冒烟测试/回归测试等
	CaseType string `json:"case_type" binding:"required"`
	// Module       模块分类 如登录模块/订单模块等
	Module string `json:"module" binding:"required"`
	// Priority     优先级 如P0/P1/P2等
	Priority string `json:"priority"`
	// IsPublic     是否公开 0-私密 1-公开 默认 0
	IsPublic int `json:"is_public"`
	// CaseContent 用例内容，包含测试步骤、预期结果等信息，格式为JSON字符串
	CaseContent json.RawMessage `json:"case_content" binding:"required"`
}
