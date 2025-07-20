//go:build integration
// +build integration

package test

import (
	"strconv"
	"testing"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/model"
)

func TestCreate(t *testing.T) {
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
