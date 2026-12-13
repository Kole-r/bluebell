package controller

type ResCode int64 // 统一的错误码类型

const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeServerBusy

	CodeNeedAuth ResCode = 2000 + iota
	CodeInvalidAuth
	CodeNeedLogin
	CodeInvalidToken
)

// 统一的错误码和错误信息映射
var codeMsgMap = map[ResCode]string{
	CodeSuccess:         "success",
	CodeInvalidParam:    "请求参数错误",
	CodeUserExist:       "用户名已存在",
	CodeUserNotExist:    "用户名不存在",
	CodeInvalidPassword: "用户名或密码错误",
	CodeServerBusy:      "服务繁忙",
	
	CodeNeedAuth:        "需要认证",
	CodeInvalidAuth:     "认证失败",
	CodeNeedLogin:       "需要登录",
	CodeInvalidToken:    "无效的token",
}

func (c ResCode) Msg() string {
	msg, ok := codeMsgMap[c]
	// 如果不存在，返回服务繁忙
	if !ok {
		msg = codeMsgMap[CodeServerBusy]
	}
	return msg
}
