package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/server"
	"github.com/kickastone/gochat/internal/service/chat"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
)

// loadConfig 加载应用配置
func loadConfig() (*config.Config, error) {
	conf, err := config.GetConfigOrLoad()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	log.Printf("config: %+v\n", conf)
	return conf, nil
}

// initializeServices 初始化数据库和Redis等服务
func initializeServices(conf *config.Config) error {
	zlog.InitLogger(conf)

	// 初始化数据库
	dao.InitDB(conf)

	// 初始化Redis
	myredis.InitRedis()

	// 初始化Kafka聊天服务
	kafkaConfig := conf.KafkaConfig
	if kafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		go chat.ChatServer.Start()
	}

	return nil
}

// startServer 启动HTTP服务器
func startServer(conf *config.Config) {
	host := conf.MainConfig.Host
	port := conf.MainConfig.Port

	go func() {
		if err := server.GE.RunTLS(fmt.Sprintf("%s:%d", host, port), conf.MainConfig.CertFile, conf.MainConfig.KeyFile); err != nil {
			log.Printf("Failed to start server: %v\n", err)
			return
		}
	}()
}

// gracefulShutdown 优雅关闭服务器
func gracefulShutdown() {
	log.Println("关闭服务器...")

	if err := myredis.DeleteAllRedisKeys(); err != nil {
		log.Printf("删除redis缓存失败: %v\n", err)
	} else {
		log.Println("删除redis缓存成功")
	}

	log.Println("服务器关闭成功")
}

func main() {
	// 加载配置
	conf, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %+v", err)
	}

	// 初始化服务
	if err := initializeServices(conf); err != nil {
		log.Fatalf("Failed to initialize services: %+v", err)
	}

	// 启动服务器
	startServer(conf)

	// 信号监听
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 等待信号
	<-quit

	// 优雅关闭
	gracefulShutdown()
}
