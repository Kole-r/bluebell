package routers

import (
	"bluebell/controller"
	"bluebell/logger"
	"bluebell/middlewares"
	"bluebell/settings"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	mode := settings.Conf.App.Mode
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// 使用自定义的日志中间件
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	// 注册路由
	r.POST("/signup", controller.SignUpHandler)
	//登录路由
	r.POST("/login", controller.LoginHandler)
	r.POST("/refresh_token", controller.RefreshTokenHandler)

	r.GET("test", middlewares.JWTAuthMiddleware(), func(ctx *gin.Context) {

		ctx.String(200, "Hello, World!")

	})
	return r
}
