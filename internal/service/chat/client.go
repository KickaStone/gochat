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
	"github.com/kickastone/gochat/internal/dto/request"
	myKafka "github.com/kickastone/gochat/internal/service/kafka"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/segmentio/kafka-go"
)

type MessageBack struct {
	Message []byte
	UUID    string
}

type Client struct {
	Conn   *Connection
	UUID   string
	ctx    context.Context
	cancel context.CancelFunc
}

const (
	readBufferSize  = 2048
	writeBufferSize = 2048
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

// 优雅关闭客户端连接
func (c *Client) Close() {
	zlog.Infof("closing client connection: %s", c.UUID)

	// 取消context，通知所有goroutine退出
	c.cancel()

	// 关闭Connection
	if c.Conn != nil {
		c.Conn.Close()
	}

	zlog.Infof("client connection closed: %s", c.UUID)
}

// 等待goroutine退出
func (c *Client) Wait() {
	// 等待context取消
	<-c.ctx.Done()
}

func NewClientInit(c *gin.Context, clientID string) {
	wsConn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		zlog.Errorf("NewClientInit: %v", err.Error())
		return
	}

	// 使用封装的Connection
	conn, err := InitConnection(wsConn, messageHandler)
	if err != nil {
		zlog.Errorf("NewClientInit: InitConnection failed: %v", err.Error())
		wsConn.Close()
		return
	}

	// 创建context和cancel函数
	ctx, cancel := context.WithCancel(context.Background())

	// kafka, client初始化等操作
	client := &Client{
		Conn:   conn,
		UUID:   clientID,
		ctx:    ctx,
		cancel: cancel,
	}

	welcomeMsg := []byte("Welcome to chat server")
	if err := client.Conn.WriteMessage(welcomeMsg); err != nil {
		zlog.Error(err.Error())
	}

	if config.GetConfig().KafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		ChatServer.SendClientToLogin(client)
	} else {
		zlog.Error("Kafka is not supported yet")
	}

	zlog.Infof("ws连接成功, NewClientInit: %v", clientID)
}

func ClientLogout(clientID string) (string, int) {
	kafkaConfig := config.GetConfig().KafkaConfig
	client := ChatServer.Clients[clientID]
	if client == nil {
		zlog.Errorf("ClientLogout: client %s not found", clientID)
		return "ws客户端不存在", -1
	}

	// 从服务器中移除客户端
	if kafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		ChatServer.SendClientToLogout(client)
	} else {
		// KafkaChatServer.SendClientToLogout(client)
		zlog.Error("Kafka is not supported yet")
	}

	logoutMsg := []byte("User logout")
	if err := client.Conn.WriteMessage(logoutMsg); err != nil {
		zlog.Error(err.Error())
	}

	client.Close()

	// 等待goroutine退出（可选，设置超时避免无限等待）
	done := make(chan struct{})
	go func() {
		client.Wait()
		close(done)
	}()

	select {
	case <-done:
		zlog.Infof("ClientLogout: client %s logout success", clientID)
	case <-time.After(5 * time.Second):
		zlog.Warnf("ClientLogout: client %s logout timeout", clientID)
	}

	return "ws登出成功", 0
}

// 处理接收的消息
func messageHandler(data []byte) {
	// 处理文本消息
	var message = request.ChatMessageRequest{}
	if err := json.Unmarshal(data, &message); err != nil {
		zlog.Error("unmarshal message error: " + err.Error())
		return
	}
	// zlog.Debugf("接受到消息为: %v", string(jsonMessage))

	if config.GetConfig().KafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
		// 直接发送到server的transmit通道
		ChatServer.SendMessageToTransmit(data)
	} else if config.GetConfig().KafkaConfig.MessageMode == constants.KAFKA_MODE_KAFKA {
		if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
			Key:   []byte(strconv.Itoa(config.GetConfig().KafkaConfig.Partition)),
			Value: data,
		}); err != nil {
			zlog.Error(err.Error())
		}
		zlog.Info("已发送消息：" + string(data))
	} else {
		zlog.Error("unsupported message mode")
	}
}

// // 处理消息的主循环
// func (c *Client) handleMessages() {
// 	zlog.Info("ws message handler start")
// 	defer func() {
// 		zlog.Info("ws message handler exit")
// 		c.cancel()
// 	}()

// 	for {
// 		select {
// 		case <-c.ctx.Done():
// 			// 收到退出信号
// 			zlog.Info("message handler received exit signal")
// 			return
// 		default:
// 			// 使用Connection读取消息
// 			jsonMessage, err := c.Conn.ReadMessage()
// 			if err != nil {
// 				zlog.Error("read message error: " + err.Error())
// 				return // 直接断开websocket
// 			}

// 			// 处理文本消息
// 			var message = request.ChatMessageRequest{}
// 			if err := json.Unmarshal(jsonMessage, &message); err != nil {
// 				zlog.Error("unmarshal message error: " + err.Error())
// 				continue
// 			}
// 			// zlog.Debugf("接受到消息为: %v", string(jsonMessage))

// 			if config.GetConfig().KafkaConfig.MessageMode == constants.KAFKA_MODE_CHANNEL {
// 				// 直接发送到server的transmit通道
// 				ChatServer.SendMessageToTransmit(jsonMessage)
// 			} else if config.GetConfig().KafkaConfig.MessageMode == constants.KAFKA_MODE_KAFKA {
// 				if err := myKafka.KafkaService.ChatWriter.WriteMessages(ctx, kafka.Message{
// 					Key:   []byte(strconv.Itoa(config.GetConfig().KafkaConfig.Partition)),
// 					Value: jsonMessage,
// 				}); err != nil {
// 					zlog.Error(err.Error())
// 				}
// 				zlog.Info("已发送消息：" + string(jsonMessage))
// 			} else {
// 				zlog.Error("unsupported message mode")
// 			}
// 		}
// 	}
// }

// // 处理发送消息的goroutine
// func (c *Client) handleSendMessages() {
// 	zlog.Info("ws send message handler start")
// 	defer func() {
// 		zlog.Info("ws send message handler exit")
// 	}()

// 	for {
// 		select {
// 		case <-c.ctx.Done():
// 			// 收到退出信号
// 			zlog.Info("send message handler received exit signal")
// 			return

// 		case messageBack, ok := <-c.SendBack:
// 			if !ok {
// 				// 通道已关闭
// 				zlog.Info("SendBack channel closed, exiting send message handler")
// 				return
// 			}

// 			// 通过 Connection 发送消息
// 			err := c.Conn.WriteMessage(messageBack.Message)
// 			if err != nil {
// 				zlog.Error("write message error: " + err.Error())
// 				return // 直接断开websocket
// 			}
// 			// log.Println("已发送消息：", messageBack.Message)
// 			// 说明顺利发送，修改状态为已发送
// 			if res := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", messageBack.UUID).Update("status", enum.MESSAGE_STATUS_SENT); res.Error != nil {
// 				zlog.Error(res.Error.Error())
// 			}
// 		}
// 	}
// }
