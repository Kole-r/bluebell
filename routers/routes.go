package routers

import (
	"bluebell/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	// 使用自定义的日志中间件
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	// 注册路由
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.GET("/hello", func(c *gin.Context) {
		zap.L().Debug(
			"this is hello func",
			zap.String("user", "ooo"),
			zap.Int("age", 18),
		)

		c.String(http.StatusOK, "hello")
	})

	r.GET("/panic", func(c *gin.Context) {
		zap.L().Debug("this is panic func")
		panic("this is a panic test")
	})

	return r
}
