//go:build integration
// +build integration

package test

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/model"
)

func initDB(t *testing.T) {
	// 设置默认配置文件路径（如果未设置CONFIG_PATH环境变量）
	if os.Getenv("CONFIG_PATH") == "" {
		os.Setenv("CONFIG_PATH", "../config/default.toml")
	}

	// 加载配置文件
	conf, err := config.GetConfigOrLoad()
	if err != nil {
		t.Fatalf("加载配置文件失败: %v", err)
	}

	// 初始化数据库连接
	if err := dao.InitDB(conf); err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
}

func TestCreate(t *testing.T) {
	initDB(t)

	userInfo := &model.UserInfo{
		UUID:      "U" + strconv.Itoa(1234567890),
		Nickname:  "apylee",
		Telephone: "1234567890",
		Email:     "1212312312@qq.com",
		Password:  "123456",
		CreatedAt: time.Now(),
		IsAdmin:   1,
	}
	_ = dao.GormDB.Create(userInfo)
}

func TestCreateSession(t *testing.T) {
	initDB(t)

	session := &model.Session{
		SendID:      "1234567890",
		ReceiveID:   "1234567890",
		ReceiveName: "apylee",
		Avatar:      "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png",
		CreatedAt:   time.Now(),
	}
	_ = dao.GormDB.Create(session)
}
