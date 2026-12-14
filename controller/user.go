package controller

import (
	"errors"

	"bluebell/logic"
	"bluebell/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func SignUpHandler(c *gin.Context) {
	// 1.获取参数和参数校验
	p := new(models.ParamSignUp)
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("SignUp with invalid param", zap.String("username", p.Username), zap.Error(err))
		ResponseErrorWithMsg(c, CodeInvalidParam, paramErrorMsg(err))
		return
	}
	// 2.业务处理
	if err := logic.SignUp(p); err != nil {
		if errors.Is(err, logic.ErrUserExists) {
			ResponseError(c, CodeUserExist)
			zap.L().Error("SignUp failed:username already exists", zap.String("username", p.Username), zap.Error(err))
			return
		}
		zap.L().Error("SignUp failed", zap.String("username", p.Username), zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, nil)

}

func LoginHandler(c *gin.Context) {
	// 1.获取参数和参数校验
	p := new(models.ParamLogin)
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("Login with invalid param", zap.String("username", p.Username), zap.Error(err))
		ResponseErrorWithMsg(c, CodeInvalidParam, paramErrorMsg(err))
		return
	}
	// 2.业务处理
	aToken,rToken, err := logic.Login(p)
	if err != nil {
		if errors.Is(err, logic.ErrUserNotFound) {
			ResponseError(c, CodeUserNotExist)
			zap.L().Error("Login failed:user not found", zap.String("username", p.Username), zap.Error(err))
			return
		}
		if errors.Is(err, logic.ErrInvalidPassword) {
			ResponseError(c, CodeInvalidPassword)
			zap.L().Error("Login failed:invalid password", zap.String("username", p.Username), zap.Error(err))
			return
		}
		zap.L().Error("Login failed", zap.String("username", p.Username), zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 3.返回响应
	ResponseSuccess(c, gin.H{
		"access_token": aToken,
		"refresh_token": rToken,
	})
}
// RefreshTokenHandler 刷新token
func RefreshTokenHandler(c *gin.Context) {
	var p models.ParamRefreshToken
	if err := c.ShouldBindJSON(&p); err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	aToken, rToken, err := logic.RefreshToken(&p)
	if errors.Is(err, logic.ErrInvalidToken) {
		ResponseError(c, CodeInvalidToken)
		return
	}
	if err != nil {
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, gin.H{
		"access_token":  aToken,
		"refresh_token": rToken,
	})
}

// paramErrorMsg 将参数校验的错误信息翻译为友好的提示
func paramErrorMsg(err error) string {
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) || len(errs) == 0 {
		return "请求格式有误，请检查 JSON 内容和字段类型"
	}

	e := errs[0] // 一次只提示第一个错误
	name := map[string]string{
		"Username":   "用户名",
		"Password":   "密码",
		"RePassword": "确认密码",
	}[e.StructField()]

	if name == "" {
		return "请求参数有误"
	}
	switch e.Tag() {
	case "required":
		return name + "必填"
	case "min":
		return name + "至少需要 " + e.Param() + " 个字符"
	case "max":
		return name + "不能超过 " + e.Param() + " 个字符"
	case "eqfield":
		return "两次输入的密码不一致"
	default:
		return "请求参数有误"
	}
}
