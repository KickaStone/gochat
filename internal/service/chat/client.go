package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/model"
	myKafka "github.com/kickastone/gochat/internal/service/kafka"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/segmentio/kafka-go"
)

type MessageBack struct {
	Message []byte
	UUID    string
}

type Client struct {
	Conn     *websocket.Conn
	UUID     string
	SendTo   chan []byte
	SendBack chan *MessageBack
}

const (
	readBufferSize  = 2048
	writeBufferSize = 2048
	sendBackTimeout = 300 * time.Millisecond
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  readBufferSize,
	WriteBufferSize: writeBufferSize,
	CheckOrigin: func(r *http.Request) bool {
		zlog.Infof("CheckOrigin: %v", r.Host)
		return true
	},
}

var ctx = context.Background()
var messageMode = config.GetConfig().KafkaConfig.MessageMode

func NewClientInit(c *gin.Context, clientID string) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		zlog.Errorf("NewClientInit: %v", err.Error())
		return
	}
	// kafka, client初始化等操作
	client := &Client{
		Conn:     conn,
		UUID:     clientID,
		SendTo:   make(chan []byte, constants.CHANNEL_SIZE),
		SendBack: make(chan *MessageBack, constants.CHANNEL_SIZE),
	}

	if messageMode == constants.KAFKA_MODE_CHANNEL {
		ChatServer.SendClientToLogin(client)
	} else {
		// KafkaChatServer.SendClientToLogin(client)
		zlog.Error("Kafka is not supported yet")
	}
	go client.Read()
	go client.Write()
	zlog.Infof("ws连接成功, NewClientInit: %v", clientID)
}

func ClientLogout(clientID string) (string, int) {
	kafkaConfig := config.GetConfig().KafkaConfig
	client := ChatServer.Clients[clientID]
	if client == nil {
		zlog.Errorf("ClientLogout: client %s not found", clientID)
		return "ws客户端不存在", -1
	}
	if kafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		ChatServer.SendClientToLogout(client)
	} else {
		// KafkaChatServer.SendClientToLogout(client)
		zlog.Error("Kafka is not supported yet")
	}
	if err := client.Conn.Close(); err != nil {
		zlog.Errorf("ClientLogout: close conn error: %v", err.Error())
	}
	close(client.SendTo)
	close(client.SendBack)
	zlog.Infof("ClientLogout: client %s logout success", clientID)
	return "ws登出成功", 0
}

// 从send通道读取消息发送给websocket
func (c *Client) Write() {
	zlog.Info("ws write goroutine start")
	for messageBack := range c.SendBack { // 阻塞状态
		// 通过 WebSocket 发送消息
		err := c.Conn.WriteMessage(websocket.TextMessage, messageBack.Message)
		if err != nil {
			zlog.Error(err.Error())
			return // 直接断开websocket
		}
		// log.Println("已发送消息：", messageBack.Message)
		// 说明顺利发送，修改状态为已发送
		if res := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", messageBack.UUID).Update("status", enum.MESSAGE_STATUS_SENT); res.Error != nil {
			zlog.Error(res.Error.Error())
		}
	}
}

// 读取websocket消息并发送给send通道
func (c *Client) Read() {
	zlog.Info("ws read goroutine start")
	for {
		// 阻塞有一定隐患，因为下面要处理缓冲的逻辑，但是可以先不做优化，问题不大
		_, jsonMessage, err := c.Conn.ReadMessage() // 阻塞状态
		if err != nil {
			zlog.Error(err.Error())
			return // 直接断开websocket
		}
		var message = request.ChatMessageRequest{}
		if err := json.Unmarshal(jsonMessage, &message); err != nil {
			zlog.Error(err.Error())
		}
		// zlog.Debugf("接受到消息为: %v", string(jsonMessage))
		if messageMode == constants.KAFKA_MODE_CHANNEL {
			// 如果server的转发channel没满，先把sendto中的给transmit
			for len(ChatServer.Transmit) < constants.CHANNEL_SIZE && len(c.SendTo) > 0 {
				sendToMessage := <-c.SendTo
				ChatServer.SendMessageToTransmit(sendToMessage)
			}
			// 根据channel容量决定消息处理方式
			switch {
			case len(ChatServer.Transmit) < constants.CHANNEL_SIZE:
				// 如果server没满，sendto空了，直接给server的transmit
				ChatServer.SendMessageToTransmit(jsonMessage)
			case len(c.SendTo) < constants.CHANNEL_SIZE:
				// 如果server满了，直接塞sendto
				c.SendTo <- jsonMessage
			default:
				// 否则考虑加宽channel size，或者使用kafka
				if err := c.Conn.WriteMessage(websocket.TextMessage, []byte("由于目前同一时间过多用户发送消息，消息发送失败，请稍后重试")); err != nil {
					zlog.Error(err.Error())
				}
			}
		} else {
			if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
				Key:   []byte(strconv.Itoa(config.GetConfig().KafkaConfig.Partition)),
				Value: jsonMessage,
			}); err != nil {
				zlog.Error(err.Error())
			}
			zlog.Info("已发送消息：" + string(jsonMessage))
		}
	}
}
