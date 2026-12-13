package main

import (
	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	"bluebell/logger"
	"bluebell/pkg/snowflake"
	"bluebell/routers"
	"bluebell/settings"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func main() {
	// 1.加载配置
	if err := settings.InitConfig(); err != nil {
		fmt.Println("init settings failed, err:", err)
		panic(err)
	}
	// 2.初始化日志
	if err := logger.InitLogger(); err != nil {
		fmt.Println("init logger failed, err:", err)
		panic(err)
	}
	//3.初始化mysql连接
	if err := mysql.Init(); err != nil {
		fmt.Println("init mysql failed, err:", err)
		panic(err)
	}

	defer mysql.CloseMysql() // 程序退出前关闭数据库连接
	//4.初始化redis连接
	if err := redis.Init(); err != nil {
		fmt.Println("init redis failed, err:", err)
		panic(err)
	}
	defer redis.CloseRedis() // 程序退出前关闭redis连接

	if err := snowflake.Init(settings.Conf.App.StartTime, settings.Conf.App.MachineID); err != nil { // 初始化雪花算法
		fmt.Println("init snowflake failed, err:", err)
		panic(err)
	}
	//5.注册路由
	r := routers.SetupRouter()
	//6.启动服务(优雅关机)
	// 创建一个 http.Server 实例
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", viper.GetInt("app.port")),
		Handler: r,
	}
	// 启动服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zap.L().Fatal("Listen", zap.Error(err))
		}
	}()

	// 等待中断信号以优雅地关闭服务器（设置 5 秒的超时时间）
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // 阻塞在此，直到接收到上述两种信号之一
	zap.L().Info("Shutdown Server ...")
	// 创建一个带超时的上下文，5 秒后超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown:", zap.Error(err))
	}
	zap.L().Info("Server exiting")
}
