// nolint
package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/pkg/zlog"
)

// TestClient 测试客户端结构体
type TestClient struct {
	BaseURL    string
	HTTPClient *http.Client
	WSConn     *websocket.Conn
	UserInfo   *respond.LoginRespond
	IsLoggedIn bool
	once       sync.Once
}

// NewTestClient 创建新的测试客户端
func NewTestClient(baseURL string) *TestClient {
	// 创建跳过TLS验证的HTTP客户端
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	httpClient := &http.Client{Transport: tr}

	return &TestClient{
		BaseURL:    baseURL,
		HTTPClient: httpClient,
		IsLoggedIn: false,
	}
}

// Register 用户注册
func (c *TestClient) Register(telephone, password, nickname string) error {
	req := request.RegisterRequest{
		Telephone: telephone,
		Password:  password,
		Nickname:  nickname,
		SmsCode:   "123456", // 测试用的固定验证码
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal register request failed: %v", err)
	}

	resp, err := c.HTTPClient.Post(c.BaseURL+"/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("register request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read register response failed: %v", err)
	}

	zlog.Infof("Register response: %s", string(body))

	// 解析响应
	var result struct {
		Message string                   `json:"message"`
		Code    int                      `json:"code"`
		Data    *respond.RegisterRespond `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("unmarshal register response failed: %v", err)
	}

	if result.Code != 0 {
		return fmt.Errorf("register failed: %s", result.Message)
	}

	zlog.Infof("Register successful: %s", result.Message)
	return nil
}

// Login 用户登录
func (c *TestClient) Login(telephone, password string) error {
	req := request.LoginRequest{
		Telephone: telephone,
		Password:  password,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal login request failed: %v", err)
	}

	resp, err := c.HTTPClient.Post(c.BaseURL+"/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("login request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read login response failed: %v", err)
	}

	zlog.Infof("Login response: %s", string(body))

	// 解析响应
	var result struct {
		Message string                `json:"message"`
		Code    int                   `json:"code"`
		Data    *respond.LoginRespond `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("unmarshal login response failed: %v", err)
	}

	if result.Code != 200 {
		return fmt.Errorf("login failed: %s", result.Message)
	}

	c.UserInfo = result.Data
	c.IsLoggedIn = true
	zlog.Infof("Login successful: %s, User: %s (%s)", result.Message, c.UserInfo.Nickname, c.UserInfo.UUID)
	return nil
}

// ConnectWebSocket 连接WebSocket
func (c *TestClient) ConnectWebSocket() error {
	if !c.IsLoggedIn {
		return fmt.Errorf("user not logged in")
	}

	wsURL := strings.Replace(c.BaseURL, "https://", "wss://", 1) + "/ws/login?client_id=" + c.UserInfo.UUID

	// 为WebSocket也配置跳过TLS验证
	dialer := websocket.DefaultDialer
	dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return fmt.Errorf("websocket connection failed: %v", err)
	}

	c.WSConn = conn
	zlog.Infof("WebSocket connection established successfully")
	return nil
}

// SendMessage 发送消息
func (c *TestClient) SendMessage(sessionID, receiveID, content string) error {
	if c.WSConn == nil {
		return fmt.Errorf("websocket not connected")
	}

	msg := request.ChatMessageRequest{
		SessionID:  sessionID, // 使用发送者UUID作为session_id
		Type:       0,         // 文本消息
		Content:    content,
		URL:        "",
		SendID:     c.UserInfo.UUID,
		SendName:   c.UserInfo.Nickname,
		SendAvatar: c.UserInfo.Avatar,
		ReceiveID:  receiveID,
		FileSize:   "",
		FileType:   "",
		FileName:   "",
		AVdata:     "",
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message failed: %v", err)
	}

	err = c.WSConn.WriteMessage(websocket.TextMessage, jsonData)
	if err != nil {
		return fmt.Errorf("send message failed: %v", err)
	}

	zlog.Infof("Message sent successfully to %s: %s", receiveID, content)
	return nil
}

// ReadMessages 读取消息
func (c *TestClient) ReadMessages() {
	if c.WSConn == nil {
		zlog.Error("WebSocket not connected")
		return
	}

	for {
		_, message, err := c.WSConn.ReadMessage()
		if err != nil {
			zlog.Errorf("Read message error: %v", err)
			return
		}
		zlog.Infof("Received message: %s", string(message))
	}
}

// Close 关闭连接
func (c *TestClient) Close() {
	c.once.Do(func() {
		logoutReq := request.WsLogoutRequest{
			OwnerID: c.UserInfo.UUID,
		}
		jsonData, err := json.Marshal(logoutReq)
		if err != nil {
			fmt.Printf("Marshal logout request failed: %v\n", err)
		}
		resp, err := c.HTTPClient.Post(c.BaseURL+"/ws/logout", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("Logout failed: %v\n", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Read logout response failed: %v\n", err)
		}
		zlog.Infof("Logout response: %s", string(body))
	})
}

// InteractiveMode 交互模式
func (c *TestClient) InteractiveMode() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== GoChat Test Client ===")
	fmt.Println("Commands:")
	fmt.Println("1. register <telephone> <password> <nickname> - 注册用户")
	fmt.Println("2. login <telephone> <password> - 登录")
	fmt.Println("3. connect - 连接WebSocket")
	fmt.Println("4. send <session_id> <receive_id> <message> - 发送消息")
	fmt.Println("5. quit - 退出")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(line)

		if len(parts) == 0 {
			continue
		}

		command := parts[0]

		switch command {
		case "register":
			if len(parts) != 4 {
				fmt.Println("Usage: register <telephone> <password> <nickname>")
				continue
			}
			err := c.Register(parts[1], parts[2], parts[3])
			if err != nil {
				fmt.Printf("Register failed: %v\n", err)
			}

		case "login":
			if len(parts) != 3 {
				fmt.Println("Usage: login <telephone> <password>")
				continue
			}
			err := c.Login(parts[1], parts[2])
			if err != nil {
				fmt.Printf("Login failed: %v\n", err)
			}

		case "connect":
			err := c.ConnectWebSocket()
			if err != nil {
				fmt.Printf("Connect WebSocket failed: %v\n", err)
			} else {
				// 启动消息读取协程
				go c.ReadMessages()
			}

		case "send":
			if len(parts) < 4 {
				fmt.Println("Usage: send <session_id> <receive_id> <message>")
				continue
			}
			sessionID := parts[1]
			receiveID := parts[2]
			message := strings.Join(parts[3:], " ")
			err := c.SendMessage(sessionID, receiveID, message)
			if err != nil {
				fmt.Printf("Send message failed: %v\n", err)
			}

		case "quit":
			c.Close()
			return

		default:
			fmt.Println("Unknown command. Type 'quit' to exit.")
		}
	}
}

// AutoTest 自动测试模式
func (c *TestClient) AutoTest() {
	zlog.Infof("Starting auto test...")

	// 生成随机用户信息
	rand.Seed(time.Now().UnixNano())
	userNum := rand.Intn(10000)
	telephone := fmt.Sprintf("138%08d", userNum)
	password := "123456"
	nickname := fmt.Sprintf("testuser_%d", userNum)

	// 1. 注册用户
	zlog.Infof("Step 1: Registering user %s", nickname)
	err := c.Register(telephone, password, nickname)
	if err != nil {
		zlog.Errorf("Register failed: %v", err)
		return
	}

	// 2. 登录
	zlog.Infof("Step 2: Logging in user %s", nickname)
	err = c.Login(telephone, password)
	if err != nil {
		zlog.Errorf("Login failed: %v", err)
		return
	}

	// 3. 连接WebSocket
	zlog.Infof("Step 3: Connecting WebSocket")
	err = c.ConnectWebSocket()
	if err != nil {
		zlog.Errorf("Connect WebSocket failed: %v", err)
		return
	}

	// 4. 启动消息读取
	go c.ReadMessages()

	// 5. 发送测试消息
	zlog.Infof("Step 4: Sending test messages")
	testMessages := []string{
		"Hello, this is a test message!",
		"Testing WebSocket communication",
		"Message from test client",
	}

	// 发送给自己（回显测试）
	for i, msg := range testMessages {
		time.Sleep(1 * time.Second)
		err = c.SendMessage("", c.UserInfo.UUID, fmt.Sprintf("%d. %s", i+1, msg))
		if err != nil {
			zlog.Errorf("Send message failed: %v", err)
		}
	}

	zlog.Infof("Auto test completed. Press Enter to exit...")
	fmt.Scanln()
	c.Close()
}

func main() {
	// 初始化日志
	zlog.InitDefaultLogger()

	// 获取服务器地址
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "https://localhost:8080"
	}

	client := NewTestClient(baseURL)
	defer client.Close()

	// 检查命令行参数
	if len(os.Args) > 1 && os.Args[1] == "auto" {
		client.AutoTest()
	} else {
		client.InteractiveMode()
	}
}
