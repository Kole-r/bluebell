package models

// Params 统一管理请求参数
type ParamSignUp struct {
	// 用户名
	Username string `json:"username" form:"username" binding:"required,min=4,max=20"` //binding是gin框架的验证标签，用的validator库
	// 密码
	Password string `json:"password" form:"password" binding:"required,min=6,max=20"`
	// 确认密码
	RePassword string `json:"re_password" form:"re_password" binding:"required,eqfield=Password"`
}

type ParamRefreshToken struct {
	AccessToken  string `json:"access_token" binding:"required"`
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ParamLogin struct {
	// 用户名
	Username string `json:"username" form:"username" binding:"required,min=4,max=20"`
	// 密码
	Password string `json:"password" form:"password" binding:"required,min=6,max=20"`
}
