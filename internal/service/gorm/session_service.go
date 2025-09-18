package gorm

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/errs"
	"github.com/kickastone/gochat/internal/model"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
	"gorm.io/gorm"
)

type sessionService struct {
}

var SessionService = &sessionService{}

func (s *sessionService) createSession(sendID, recvID string) (msg string, sessionID string, code int) {
	msg = constants.SYSTEM_ERROR
	code = 0

	sendUser := UserInfoService.FindUserInfo(sendID)
	recvUser := UserInfoService.FindUserInfo(recvID)

	if sendUser.UUID == "" || recvUser.UUID == "" {
		zlog.Errorf("用户不存在, sendUser ID %s, recvUser ID %s", sendID, recvID)
	}
	// 检查是否可以发起聊天
	if msg, ok, code := s.checkOpenSessionAllowed(sendID, recvID); !ok {
		return msg, "", code
	}

	var session model.Session
	session.UUID = random.GetUUID()
	session.SendID = sendID
	session.ReceiveID = recvID
	session.ReceiveName = recvUser.Nickname
	session.Avatar = recvUser.Avatar

	err := dao.GormDB.Create(&session).Error
	if err != nil {
		zlog.Error(err.Error())
		return
	}

	sessionJSON, err := json.Marshal(session)
	if err != nil {
		zlog.Error(err.Error())
		return
	}

	if !myredis.AddSession(sendID, sessionID, string(sessionJSON)) {
		return
	}

	msg = errs.OK
	return
}

func (s *sessionService) checkOpenSessionAllowed(sendID, receivedID string) (string, bool, int) {
	var contact model.UserContact
	if res := dao.GormDB.Where("user_id = ? and contact_id = ?", sendID, receivedID).First(&contact); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return "对方不是你的好友，无法发起会话", false, -2
		}
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, false, -1
	}
	switch contact.Status {
	case enum.CONTACT_STATUS_BLACK:
		return "你已将对方拉黑，无法发起会话", false, -2
	case enum.CONTACT_STATUS_BLACKED:
		return "对方已将你拉黑，无法发起会话", false, -3
	}
	var user model.UserInfo
	if res := dao.GormDB.Where("uuid = ?", receivedID).First(&user); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, false, -1
	}
	if user.Status == enum.USER_STATUS_DISABLE {
		zlog.Info("对方已被禁用，无法发起会话")
		return "对方已被禁用, 无法发起会话", false, -2
	}

	return errs.OK, true, 0
}

func (s *sessionService) OpenSession(req request.OpenSessionRequest) (string, string, int) {
	// 检查是否已经创建session
	zlog.Debugf("OpenSession: %+v", req)
	var session model.Session
	if res := dao.GormDB.Where("send_id = ? and receive_id = ?", req.SendID, req.ReceiveID).First(&session); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			zlog.Info("会话不存在，创建会话")
			return s.createSession(req.SendID, req.ReceiveID)
		}
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	sessionJSON, _ := json.Marshal(session)
	myredis.AddSession(req.SendID, session.UUID, string(sessionJSON)) // refresh redis
	return errs.OK, session.UUID, 0
}

func (s *sessionService) DeleteSession(sessionID string) (string, int) {
	var session model.Session
	if res := dao.GormDB.Where("uuid = ?", sessionID).First(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}
	zlog.Debugf("DeleteSession: %+v", session)

	session.DeletedAt.Valid = true
	session.DeletedAt.Time = time.Now()

	if res := dao.GormDB.Save(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	myredis.DeleteSession(session.SendID, sessionID)
	return errs.OK, 0
}

// DeleteAllSession 清理数据库和redis中所有该user的session
func (s *sessionService) DeleteAllSession(ownerID string) (string, int) {
	err := dao.GormDB.Where("send_id = ? or receive_id = ?", ownerID).Delete(&model.Session{}).Error
	if err != nil {
		zlog.Errorf("删除用户session错误: %+v", err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 延迟删除redis
	time.Sleep(200 * time.Millisecond)
	myredis.DeleteSessionList(ownerID)

	return errs.OK, 0
}
