package mysql

import "errors"

// 定义一些常用的错误变量，供其他包使用
var (
	ErrorUserExist              = errors.New("用户已存在")
	ErrorUserNotExist           = errors.New("用户不存在")
	ErrorInvalidPassword        = errors.New("密码错误")
	ErrorCaseExist              = errors.New("用例已存在")
	ErrorCaseNotExist           = errors.New("用例不存在")
	ErrorNoPermission           = errors.New("没有权限访问该用例")
	ErrorSuiteExist             = errors.New("用例集已存在")
	ErrorInsertTask             = errors.New("插入任务失败")
	ErrorInsertTaskCaseRelation = errors.New("插入任务与用例关联信息失败")
	ErrorTaskExist              = errors.New("任务已存在")
)
