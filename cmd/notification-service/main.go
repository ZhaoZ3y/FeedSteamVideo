package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/ZhaoZ3y/feedvideo/internal/cache"
	"github.com/ZhaoZ3y/feedvideo/internal/config"
	"github.com/ZhaoZ3y/feedvideo/internal/logger"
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

	// 初始化 Redis
	redisClient, err := cache.InitRedis(&cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to initialize redis", zap.Error(err))
	}
	defer cache.Close(redisClient)

	logger.Info("Notification service started", zap.Int("port", cfg.Server.Port))

	// 监听信号以优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Notification service stopped")
}
