package controller

//定义可能报的错

type ResCode int64

// ------------ 通用错误码（1000-1999）------------
const (
	CodeSuccess      ResCode = 1000 // 成功
	CodeInvalidParam ResCode = 1001 // 参数无效
	CodeServerBusy   ResCode = 1002 // 服务器繁忙
	CodeNeedLogin    ResCode = 1003 // 需要登录
	CodeInvalidToken ResCode = 1004 // 令牌无效
)

// ------------ 用户模块错误码（2000-2999）------------
const (
	CodeUserExists      ResCode = 2001 // 用户已存在
	CodeUserNotExists   ResCode = 2002 // 用户不存在
	CodeInvalidPassword ResCode = 2003 // 密码错误
	CodeInvalidUser     ResCode = 2004 // 用户无效
	CodeNotSamePassword ResCode = 2005 // 两次输入的密码不一致
)

// ------------ 脚本模块错误码（3000-3999）------------
const (
	CodeScriptExists    ResCode = 3001 // 脚本已存在
	CodeScriptNotExists ResCode = 3002 // 脚本不存在
	CodeRunScriptFailed ResCode = 3003 // 运行脚本失败
)

// ------------ 任务/设备模块错误码（4000-4999）------------
const (
	CodeTaskNotExists ResCode = 4001 // 任务不存在
	CodeCmdRunFailed  ResCode = 4002 // 命令执行失败
	CodeNoDevices     ResCode = 4003 // 无可用设备
)

var codeMsgMap = map[ResCode]string{
	CodeSuccess:         "success",
	CodeInvalidParam:    "请求参数错误",
	CodeUserExists:      "用户已存在",
	CodeUserNotExists:   "用户不存在",
	CodeInvalidPassword: "用户名或密码错误",
	CodeServerBusy:      "服务器繁忙",
	CodeNeedLogin:       "需要登录",
	CodeInvalidToken:    "无效的Token",
	CodeScriptExists:    "脚本已存在",
	CodeScriptNotExists: "脚本不存在",
	CodeInvalidUser:     "用户不对应",
	CodeRunScriptFailed: "脚本运行初始化失败",
	CodeTaskNotExists:   "任务不存在",
	CodeCmdRunFailed:    "cmd命令执行失败",
	CodeNoDevices:       "没有可用的设备",
	CodeNotSamePassword: "两次输入的密码不一致",
}

func (res ResCode) Msg() string {
	msg, ok := codeMsgMap[res]
	if !ok {
		msg = codeMsgMap[CodeInvalidParam]
	}
	return msg
}
