package kafka

import (
	"time"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/segmentio/kafka-go"
)

type kafkaService struct {
	ChatWriter *kafka.Writer
	ChatReader *kafka.Reader
	KafkaConn  *kafka.Conn
}

var KafkaService = &kafkaService{}

func (k *kafkaService) KafkaInit() {
	kafkaConfig := config.GetConfig().KafkaConfig
	k.ChatWriter = &kafka.Writer{
		Addr:                   kafka.TCP(kafkaConfig.HostPort),
		Topic:                  kafkaConfig.ChatTopic,
		Balancer:               &kafka.Hash{},
		WriteTimeout:           kafkaConfig.Timeout * time.Second,
		RequiredAcks:           kafka.RequireNone,
		AllowAutoTopicCreation: false,
	}

	k.ChatReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{kafkaConfig.HostPort},
		Topic:          kafkaConfig.ChatTopic,
		CommitInterval: kafkaConfig.Timeout * time.Second,
		GroupID:        "chat",
		StartOffset:    kafka.LastOffset,
	})
}

func (k *kafkaService) KafkaClose() {
	if err := k.ChatWriter.Close(); err != nil {
		zlog.Errorf("KafkaClose: close chat writer error: %v", err.Error())
	}
	if err := k.ChatReader.Close(); err != nil {
		zlog.Errorf("KafkaClose: close chat reader error: %v", err.Error())
	}
}

func (k *kafkaService) CreateTopic() {
	kafkaConfig := config.GetConfig().KafkaConfig
	chatTopic := kafkaConfig.ChatTopic

	var err error
	k.KafkaConn, err = kafka.Dial("tcp", kafkaConfig.HostPort)
	if err != nil {
		zlog.Errorf("CreateTopic: dial kafka error: %v", err.Error())
		return
	}

	topicConfigs := []kafka.TopicConfig{
		{
			Topic:             chatTopic,
			NumPartitions:     kafkaConfig.Partition,
			ReplicationFactor: 1,
		},
	}

	if err := k.KafkaConn.CreateTopics(topicConfigs...); err != nil {
		zlog.Errorf("CreateTopic: create topic error: %v", err.Error())
	}
}
