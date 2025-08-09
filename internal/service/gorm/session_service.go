package gorm

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/internal/errs"
	"github.com/kickastone/gochat/internal/model"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type sessionService struct {
}

var SessionService = &sessionService{}

func (s *sessionService) CreateSession(req request.CreateSessionRequest) (string, string, int) {
	var user model.UserInfo
	if res := dao.GormDB.Where("uuid = ?", req.SendID).First(&user); res.Error != nil {
		zlog.Error("发送用户不存在")
		return constants.SYSTEM_ERROR, "", -1
	}

	var receiveUser model.UserInfo
	if res := dao.GormDB.Where("uuid = ?", req.ReceiveID).First(&receiveUser); res.Error != nil {
		zlog.Error("接收用户不存在")
		return constants.SYSTEM_ERROR, "", -1
	}

	if receiveUser.Status == enum.USER_STATUS_DISABLE {
		zlog.Error("接收用户已被禁用")
		return errs.SessionCreateFailed, "", -2
	}

	// 可选检查是否为好友，有没有被拉黑

	var session model.Session
	session.UUID = random.GetUUID()
	session.SendID = req.SendID
	session.ReceiveID = req.ReceiveID
	session.ReceiveName = user.Nickname
	session.Avatar = user.Avatar

	if res := dao.GormDB.Create(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	if err := myredis.DelKeysWithPattern("group_session_list_" + req.SendID); err != nil {
		zlog.Error(err.Error())
	}
	if err := myredis.DelKeysWithPattern("session_list_" + req.ReceiveID); err != nil {
		zlog.Error(err.Error())
	}

	return errs.SessionCreateAllowed, session.UUID, 0
}

func (s *sessionService) CheckOpenSessionAllowed(sendID, receivedID string) (string, bool, int) {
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

	return errs.SessionCreateAllowed, true, 0
}

func (s *sessionService) OpenSession(req request.OpenSessionRequest) (string, string, int) {
	zlog.Info("OpenSession", zap.Any("req", req))
	rspString, err := myredis.GetKeyOrError("session_" + req.SendID + "_" + req.ReceiveID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// redis 中不存在 查找数据库
			var session model.Session
			if res := dao.GormDB.Where("send_id = ? and receive_id = ?", req.SendID, req.ReceiveID).First(&session); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("会话不存在，创建会话")
					return s.CreateSession(request.CreateSessionRequest(req))
				}
				zlog.Error(res.Error.Error())
				return constants.SYSTEM_ERROR, "", -1
			}
			return "会话创建成功", session.UUID, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, "", -1
	}
	var session model.Session
	if err := json.Unmarshal([]byte(rspString), &session); err != nil {
		zlog.Error(err.Error())
	}
	return errs.SessionCreateAllowed, session.UUID, 0
}

func (s *sessionService) GetUserSessionList(ownerID string) (string, []respond.UserSessionListRespond, int) {
	rspString, err := myredis.GetKeyOrError("group_session_list_" + ownerID)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var sessionList []model.Session
			if res := dao.GormDB.Order("created_at desc").Where("send_id = ?", ownerID).Find(&sessionList); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("未创建会话")
					return "未创建会话", nil, 0
				}
				zlog.Error(res.Error.Error())
				return constants.SYSTEM_ERROR, nil, -1
			}

			var sessionListRsp []respond.UserSessionListRespond
			for i := 0; i < len(sessionList); i++ {
				sessionListRsp = append(sessionListRsp, respond.UserSessionListRespond{
					SessionID: sessionList[i].UUID,
					Avatar:    sessionList[i].Avatar,
					UserID:    sessionList[i].SendID,
					UserName:  sessionList[i].ReceiveName,
				})
			}

			rspString, err := json.Marshal(sessionListRsp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := myredis.SetKeyWithExpire("session_list_"+ownerID, string(rspString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return "获取会话列表成功", sessionListRsp, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var rsp []respond.UserSessionListRespond
	if err := json.Unmarshal([]byte(rspString), &rsp); err != nil {
		zlog.Error(err.Error())
	}
	return "获取会话列表成功", rsp, 0
}

func (s *sessionService) DeleteSession(ownerID, sessionID string) (string, int) {
	var session model.Session
	if res := dao.GormDB.Where("uuid = ?", sessionID).Find(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	session.DeletedAt.Valid = true
	session.DeletedAt.Time = time.Now()

	if res := dao.GormDB.Save(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	if err := myredis.DelKeysWithPattern("group_session_list_" + ownerID); err != nil {
		zlog.Error(err.Error())
	}
	if err := myredis.DelKeysWithPattern("session_list_" + ownerID); err != nil {
		zlog.Error(err.Error())
	}

	return "删除会话成功", 0
}
