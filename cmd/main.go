package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/internal/server"
	"github.com/kickastone/gochat/internal/service/chat"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
	"go.uber.org/zap"
)

func main() {
	conf := config.GetConfig()
	host := conf.MainConfig.Host
	port := conf.MainConfig.Port
	// kafka 初始化
	kafkaConfig := conf.KafkaConfig
	if kafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		go chat.ChatServer.Start()
	}
	go func() {
		if err := server.GE.RunTLS(fmt.Sprintf("%s:%d", host, port), conf.MainConfig.CertFile, conf.MainConfig.KeyFile); err != nil {
			zlog.Fatal("Failed to start server", zap.Error(err))
			return
		}
	}()

	// 信号监听
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 等待信号
	<-quit

	zlog.Info("关闭服务器...")

	if err := myredis.DeleteAllRedisKeys(); err != nil {
		zlog.Error("删除redis缓存失败", zap.Error(err))
	} else {
		zlog.Info("删除redis缓存成功")
	}

	zlog.Info("服务器关闭成功")
}
