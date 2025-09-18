package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/internal/model"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	Clients  map[string]*Client
	mutex    *sync.Mutex
	Transmit chan []byte  // 转发通道
	Login    chan *Client // 登录通道
	Logout   chan *Client // 退出通道
}

var ChatServer *Server

var (
	TransmitChanSize = 1000
	LoginChanSize    = 1000
	LogoutChanSize   = 1000
)

func init() {
	ChatServer = &Server{
		Clients:  make(map[string]*Client),
		mutex:    &sync.Mutex{},
		Transmit: make(chan []byte, TransmitChanSize),
		Login:    make(chan *Client, LoginChanSize),
		Logout:   make(chan *Client, LogoutChanSize),
	}
}

// 将https://127.0.0.1:8080/static/xx 转为 /static/xx
func normalizePath(path string) string {
	return path
}

func (s *Server) Start() {
	for {
		select {
		case c := <-s.Login:
			s.handleLogin(c)
		case c := <-s.Logout:
			s.handleLogout(c)
		case data := <-s.Transmit:
			s.handleInbound(data)
		}
	}
}

func (s *Server) Close() {
	close(s.Login)
	close(s.Logout)
	close(s.Transmit)
}

func (s *Server) SendClientToLogin(client *Client) {
	s.mutex.Lock()
	s.Login <- client
	s.mutex.Unlock()
}

func (s *Server) SendClientToLogout(client *Client) {
	s.mutex.Lock()
	s.Logout <- client
	s.mutex.Unlock()
}

func (s *Server) SendMessageToTransmit(message []byte) {
	s.mutex.Lock()
	s.Transmit <- message
	s.mutex.Unlock()
}

func (s *Server) RemoveClient(uuid string) {
	s.mutex.Lock()
	delete(s.Clients, uuid)
	s.mutex.Unlock()
}

func (s *Server) handleLogin(c *Client) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, ok := s.Clients[c.UUID]; ok {
		zlog.Infof("Client %s already login", c.UUID)
		s.mutex.Unlock()
		return
	}
	s.Clients[c.UUID] = c
	zlog.Infof("Client %s login success", c.UUID)
}

func (s *Server) handleLogout(c *Client) {
	s.RemoveClient(c.UUID)
	zlog.Infof("Client %s remove from server.", c.UUID)
}

func (s *Server) handleInbound(data []byte) {
	var req request.ChatMessageRequest
	if err := json.Unmarshal(data, &req); err != nil {
		zlog.Error(err.Error())
		return
	}

	// check session valid
	err := checkSessionValid(req.SendID, req.ReceiveID, req.SessionID)
	if err != nil {
		zlog.Errorf("session 无效, error: %+v", err)
		return
	}

	// check message valid
	if len(req.Content) == 0 {
		zlog.Error("handleInbound: content is empty")
		return
	}
	s.processText(req)
}

func (s *Server) processText(req request.ChatMessageRequest) {
	msg := buildMessage(req)
	err := maybePersist(msg) // 统一处理normalizePath + 落库策略
	if err != nil {
		zlog.Error("processText: maybePersist: " + err.Error())
		return
	}
	rsp, err := makeUserOrGroupDTO(msg) // 内部判断user/group + 返回 []byte
	if err != nil {
		zlog.Error("makeUserOrGroupDTO: " + err.Error())
		return
	}
	deliver(s, msg, rsp)       // 统一广播，内部调用 deliverToUser / deliverToGroup
	updateCacheAsync(msg, rsp) // 异步刷新缓存
}

func buildMessage(req request.ChatMessageRequest) model.Message {
	msg := model.Message{
		UUID:       random.GetUUID(),
		SessionID:  req.SessionID,
		Type:       req.Type,
		Content:    "",
		URL:        req.URL,
		SendID:     req.SendID,
		SendName:   req.SendName,
		SendAvatar: req.SendAvatar,
		ReceiveID:  req.ReceiveID,
		FileType:   req.FileType,
		FileName:   req.FileName,
		FileSize:   req.FileSize,
		Status:     enum.MESSAGE_STATUS_UNSENT,
		AVdata:     "",
		CreatedAt:  time.Now(),
	}
	msg.Content = req.Content
	msg.SendAvatar = normalizePath(msg.SendAvatar)
	return msg
}

func maybePersist(msg model.Message) error {
	if res := dao.GormDB.Create(&msg); res.Error != nil {
		zlog.Error("消息入库失败: " + res.Error.Error())
		return res.Error
	}
	zlog.Infof("消息入库: %v", msg)
	return nil
}

func makeUserOrGroupDTO(msg model.Message) ([]byte, error) {
	userMessageRsp := respond.GetMessageListRespond{
		SendID:     msg.SendID,
		SendName:   msg.SendName,
		SendAvatar: msg.SendAvatar,
		ReceiveID:  msg.ReceiveID,
		Type:       msg.Type,
		Content:    msg.Content,
		URL:        msg.URL,
		FileType:   msg.FileType,
		FileName:   msg.FileName,
		FileSize:   msg.FileSize,
		CreatedAt:  msg.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	json, err := json.Marshal(userMessageRsp)
	if err != nil {
		zlog.Error(err.Error())
		return nil, err
	}
	zlog.Info("makeUserOrGroupDTO: " + string(json))
	return json, nil
}

func deliver(s *Server, msg model.Message, rsp []byte) {
	deliverToUser(s, msg.UUID, msg.SendID, msg.ReceiveID, rsp)
}

func deliverToUser(s *Server, msgID, sendID, recvID string, rsp []byte) {
	var recv, send *Client
	back := &MessageBack{Message: rsp, UUID: msgID}

	s.mutex.Lock()
	recv = s.Clients[recvID]
	send = s.Clients[sendID]
	s.mutex.Unlock()

	// 锁外发送，避免阻塞扩大临界区
	if recv != nil {
		sendBack(recv, back)
	}
	if send != nil {
		sendBack(send, back) // 后端回显
	}
}

func sendBack(c *Client, back *MessageBack) bool {
	err := c.Conn.WriteMessage(back.Message)
	if err != nil {
		zlog.Error("sendBack failed: " + err.Error())
		return false
	}
	return true
}

// func deliverToGroup(s *Server, sendID, recvID string, rsp []byte)

func updateCacheAsync(msg model.Message, rsp []byte) {
	go func() {
		var rspData respond.GetMessageListRespond
		if err := json.Unmarshal(rsp, &rspData); err != nil {
			zlog.Error("updateCacheAsync: " + err.Error())
			return
		}
		key := "message_list_" + msg.SendID + "_" + msg.ReceiveID
		if err := appendJSONSliceAndSetEx(key, rspData, 60*time.Second); err != nil {
			zlog.Error("updateCacheAsync: " + err.Error())
		}
	}()
}

func appendJSONSliceAndSetEx[T any](key string, value T, timeout time.Duration) error {
	rspString, err := myredis.GetKeyOrError(key)
	zlog.Debugf("appendJSONSliceAndSetEx: %s", rspString)
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return err
		}
		var empty []T
		b, mErr := json.Marshal(append(empty, value))
		if mErr != nil {
			return mErr
		}
		return myredis.SetKeyWithExpire(key, string(b), timeout)
	}

	// 解析旧数据
	var arr []T
	if uErr := json.Unmarshal([]byte(rspString), &arr); uErr != nil {
		zlog.Error("appendJSONSliceAndSetEx: " + uErr.Error())
		return uErr
	}

	arr = append(arr, value)
	b, mErr := json.Marshal(arr)
	if mErr != nil {
		return mErr
	}
	return myredis.SetKeyWithExpire(key, string(b), timeout)
}

func checkSessionValid(sendID, receiveID, sessionID string) error {
	sessionInfo := myredis.GetSession(sendID, sessionID)
	var session model.Session
	err := json.Unmarshal([]byte(sessionInfo), &session)
	if err != nil {
		return fmt.Errorf("checkSessionValid: session解析失败, error: %v", err.Error())
	}

	// 检查session发送和接受方
	if session.ReceiveID != receiveID {
		return errors.New("接收方不正确")
	}
	if session.SendID != sendID {
		return errors.New("发送方不正确")
	}
	return nil
}
