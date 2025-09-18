package gorm

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/internal/model"
	myredis "github.com/kickastone/gochat/internal/service/redis"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type userInforService struct{}

var UserInfoService = &userInforService{}

// Login 登录
func (u *userInforService) Login(loginReq request.LoginRequest) (string, *respond.LoginRespond, int) {
	password := loginReq.Password
	var user model.UserInfo
	res := dao.GormDB.First(&user, "telephone = ?", loginReq.Telephone)
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			message := "用户不存在， 请注册"
			zlog.Error(message)
			return message, nil, -2
		}
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	if user.Password != password {
		message := "密码错误"
		zlog.Error(message)
		return message, nil, -2
	}

	loginRsp := &respond.LoginRespond{
		UUID:      user.UUID,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Avatar:    user.Avatar,
		Email:     user.Email,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}

	year, month, day := user.CreatedAt.Date()
	loginRsp.Birthday = fmt.Sprintf("%d.%d.%d", year, month, day)

	return "登录成功", loginRsp, 0
}

// checkTelephoneExist 检查手机号是否存在
func (u *userInforService) checkTelephoneExist(telephone string) (string, int) {
	var user model.UserInfo
	// gorm 默认排除软删除
	res := dao.GormDB.First(&user, "telephone = ?", telephone)
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			zlog.Info("手机号不存在，可以注册")
			return "", 0
		}
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}
	zlog.Error("手机号已存在, 注册失败")
	return "手机号已存在", -2
}

// Register 注册
func (u *userInforService) Register(registerReq request.RegisterRequest) (string, *respond.RegisterRespond, int) {
	// key := "auth_code_" + registerReq.Telephone
	// redis 验证验证码

	// 判断手机号是否已经存在
	message, ret := u.checkTelephoneExist(registerReq.Telephone)
	if ret != 0 {
		return message, nil, ret
	}

	// gorm创建用户
	var newUser model.UserInfo
	newUser.UUID = random.GetUUID()
	newUser.Telephone = registerReq.Telephone
	newUser.Password = registerReq.Password
	newUser.Nickname = registerReq.Nickname
	newUser.Avatar = "https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png"
	newUser.CreatedAt = time.Now()
	newUser.IsAdmin = 0
	newUser.Status = enum.USER_STATUS_NORMAL
	// 返回用户信息
	res := dao.GormDB.Create(&newUser)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	newUser.LastOnlineAt = sql.NullTime{Time: time.Now(), Valid: true}
	registerRsp := &respond.RegisterRespond{
		UUID:      newUser.UUID,
		Nickname:  newUser.Nickname,
		Telephone: newUser.Telephone,
		Avatar:    newUser.Avatar,
		Email:     newUser.Email,
		Gender:    newUser.Gender,
		Birthday:  newUser.Birthday,
		Signature: newUser.Signature,
		IsAdmin:   newUser.IsAdmin,
		Status:    newUser.Status,
	}
	year, month, day := newUser.CreatedAt.Date()
	registerRsp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

	return "注册成功", registerRsp, 0
}

// UpdateUserInfo 修改用户信息
func (u *userInforService) UpdateUserInfo(updateReq request.UpdateUserInfoRequest) (string, int) {
	var user model.UserInfo
	res := dao.GormDB.First(&user, "uuid = ?", updateReq.UUID)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if updateReq.Nickname != "" {
		user.Nickname = updateReq.Nickname
	}
	if updateReq.Avatar != "" {
		user.Avatar = updateReq.Avatar
	}
	if updateReq.Email != "" {
		user.Email = updateReq.Email
	}
	if updateReq.Birthday != "" {
		user.Birthday = updateReq.Birthday
	}
	if updateReq.Signature != "" {
		user.Signature = updateReq.Signature
	}

	res = dao.GormDB.Save(&user)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "修改用户信息成功", 0
}

func (u *userInforService) GetUserInfo(uuid string) (string, *respond.GetUserInfoRespond, int) {
	// redis
	zlog.Info(fmt.Sprintf("查询用户信息 uuid: %s", uuid))
	rspString, err := myredis.GetKeyOrError("user_info_" + uuid)
	if err != nil {
		// 如果redis中没有，则从数据库中查询
		if err == redis.Nil {

			var user model.UserInfo
			res := dao.GormDB.First(&user, "uuid = ?", uuid)
			if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				zlog.Error("用户不存在")
				return "用户不存在", nil, -2
			}

			if res.Error != nil {
				zlog.Error(res.Error.Error())
				return constants.SYSTEM_ERROR, nil, -1
			}

			getUserInfoRsp := &respond.GetUserInfoRespond{
				UUID:      user.UUID,
				Nickname:  user.Nickname,
				Telephone: user.Telephone,
				Avatar:    user.Avatar,
				Email:     user.Email,
				Gender:    user.Gender,
				Birthday:  user.Birthday,
				Signature: user.Signature,
				CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
				IsAdmin:   user.IsAdmin,
				Status:    user.Status,
			}
			return "获取用户信息成功", getUserInfoRsp, 0
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var rsp respond.GetUserInfoRespond
	err = json.Unmarshal([]byte(rspString), &rsp)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	return "获取用户信息成功", &rsp, 0
}

func (u *userInforService) FindUserInfo(uuid string) (user model.UserInfo) {
	res := dao.GormDB.Where("uuid = ?", uuid).First(&user)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
	}
	return
}
