package logic

import "errors"

var (
	ErrorUpdateCaseFailed   = errors.New("更新用例失败")
	ErrorInvalidUpdateField = errors.New("无效的更新字段")
)
