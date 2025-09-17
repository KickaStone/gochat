// 封装websocket连接
// 参考https://www.topgoer.com/其他/封装websocket.html
package chat

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kickastone/gochat/pkg/zlog"
)

type Connection struct {
	c         *websocket.Conn
	inChan    chan []byte
	outChan   chan []byte
	closeChan chan byte
	mutex     sync.Mutex
	isClosed  bool
	handler   atomic.Value
}

var (
	keepAliveInterval = 10 * time.Second
)

// 初始化长连接
func InitConnection(wsConn *websocket.Conn, handler func(data []byte)) (conn *Connection, err error) {
	conn = &Connection{
		c:         wsConn,
		inChan:    make(chan []byte, 1000),
		outChan:   make(chan []byte, 1000),
		closeChan: make(chan byte, 1),
		handler:   atomic.Value{},
	}
	conn.SetHandler(handler)
	// 启动读协程
	go conn.readLoop()
	// 启动写协程
	go conn.writeLoop()
	return
}

func (conn *Connection) SetHandler(handler func(data []byte)) {
	conn.handler.Store(handler)
}

// 读取websocket消息
func (conn *Connection) ReadMessage() (data []byte, err error) {
	select {
	case data = <-conn.inChan:
	case <-conn.closeChan:
		err = errors.New("connection is closed")
	}
	return
}

// 发送消息到websocket
func (conn *Connection) WriteMessage(data []byte) (err error) {
	select {
	case conn.outChan <- data:
	case <-conn.closeChan:
		err = errors.New("connection is closed")
	}
	return
}

// 关闭连接
func (conn *Connection) Close() {
	// 线程安全的Close,可重入
	conn.c.Close()

	// 只执行一次
	conn.mutex.Lock()
	if !conn.isClosed {
		close(conn.closeChan)
		conn.isClosed = true
	}
	conn.mutex.Unlock()
}

func (conn *Connection) readLoop() {
	var (
		messageType int
		data        []byte
		err         error
	)
	for {
		messageType, data, err = conn.c.ReadMessage()
		if err != nil {
			goto ERR
		}
		zlog.Debugf("receive message from client: %s, message type: %d", string(data), messageType)
		handler := conn.handler.Load().(func(data []byte))
		handler(data)

		select {
		case <-conn.closeChan:
			goto ERR
		default:
		}
	}
ERR:
	conn.Close()
}

func (conn *Connection) writeLoop() {
	var (
		data []byte
		err  error
	)
	ticker := time.NewTicker(keepAliveInterval)
	defer ticker.Stop()
	for {
		select {
		case data = <-conn.outChan:
			zlog.Debugf("send message to client: %s", string(data))
			if err = conn.c.WriteMessage(websocket.TextMessage, data); err != nil {
				zlog.Errorf("write message error: %v", err)
				goto ERR
			}
		case <-conn.closeChan:
			goto ERR
		case <-ticker.C:
			zlog.Debugf("send ping to client")
			if err = conn.c.WriteMessage(websocket.PingMessage, []byte("ping")); err != nil {
				goto ERR
			}
		}
	}
ERR:
	conn.Close()
}
