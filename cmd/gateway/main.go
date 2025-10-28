package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/ZhaoZ3y/feedvideo/internal/config"
	"github.com/ZhaoZ3y/feedvideo/internal/logger"
	"github.com/ZhaoZ3y/feedvideo/internal/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "configuration file path")
	flag.Parse()

	// 初始化日志
	if err := logger.Init("info", "stdout", 100, 3, 7); err != nil {
		panic(err)
	}
	defer logger.Sync()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// 创建 Gin 引擎
	router := gin.Default()

	// 注册中间件
	router.Use(middleware.RequestLogger())
	router.Use(middleware.CORS())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.Recovery())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// TODO: 注册 API 路由

	// 启动服务器
	logger.Info("API Gateway started", 
		zap.String("addr", cfg.Server.Addr),
		zap.Int("port", cfg.Server.Port),
	)

	go func() {
		if err := router.Run(":8080"); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 监听信号以优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("API Gateway stopped")
}
