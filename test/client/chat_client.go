package chat

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/websocket"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/model"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
)

var (
	user_list  []*model.UserInfo
	base_url   string
	httpClient *http.Client
)

func createUser() {
	nickname := "testuesr_" + strconv.Itoa(len(user_list))

	user := model.UserInfo{
		UUID:      random.GetUUID(),
		Nickname:  nickname,
		Telephone: strconv.Itoa(int(math.Abs(float64(random.GetRandomInt(11))))),
		Email:     nickname + "@gmail.com",
		Avatar:    "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png",
		Password:  "123456",
		IsAdmin:   0,
		Status:    0,
	}
	user_list = append(user_list, &user)
	zlog.Infof("createUser: %v", user)

	// use post to create user
	req := request.RegisterRequest{
		Telephone: user.Telephone,
		Password:  user.Password,
		Nickname:  user.Nickname,
		SmsCode:   "123456",
	}
	json, err := json.Marshal(req)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	rsp, err := httpClient.Post(base_url+"/register", "application/json", bytes.NewBuffer(json))
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	zlog.Infof("createUser: %v", string(body))
}

func createSendMessage(sendFrom *model.UserInfo, sendTo *model.UserInfo) []byte {
	content := "test message send by " + sendFrom.Nickname + ", to " + sendTo.Nickname
	chatMsg := request.ChatMessageRequest{
		SessionID:  sendFrom.UUID,
		Type:       0,
		Content:    content,
		URL:        "",
		SendID:     sendFrom.UUID,
		SendName:   sendFrom.Nickname,
		SendAvatar: sendFrom.Avatar,
		ReceiveID:  sendTo.UUID,
		FileSize:   "",
		FileType:   "",
		FileName:   "",
		AVdata:     "",
	}
	json, err := json.Marshal(chatMsg)
	if err != nil {
		zlog.Error(err.Error())
		return nil
	}
	return json
}

func main1() {
	// base url
	zlog.InitDefaultLogger()
	user_list = make([]*model.UserInfo, 0)
	base_url = os.Getenv("BASE_URL")
	if base_url == "" {
		base_url = "https://localhost:8080"
	}

	// 创建跳过TLS验证的HTTP客户端
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	httpClient = &http.Client{Transport: tr}
	createUser()
	createUser()
	ws_url := "wss://" + base_url[8:] + "/ws/login?client_id=" + user_list[0].UUID
	// 为WebSocket也配置跳过TLS验证
	dialer := websocket.DefaultDialer
	dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	conn, _, err := dialer.Dial(ws_url, nil)
	if err != nil {
		zlog.Error(err.Error())
		return
	}
	zlog.Infof("establish ws connection success")
	conn.WriteMessage(websocket.TextMessage, createSendMessage(user_list[0], user_list[1]))
	// conn.ReadMessage()
	zlog.Infof("send message success")
}
