package gorm

import (
	"time"

	"github.com/kickastone/gochat/internal/dao"
	"github.com/kickastone/gochat/internal/dto/request"
	"github.com/kickastone/gochat/internal/dto/respond"
	"github.com/kickastone/gochat/internal/model"
	"github.com/kickastone/gochat/pkg/constants"
	"github.com/kickastone/gochat/pkg/enum"
	"github.com/kickastone/gochat/pkg/util/random"
	"github.com/kickastone/gochat/pkg/zlog"
)

type contactService struct {
}

var ContactService = &contactService{}

// getContactListByType 根据联系人类型获取联系人列表的通用方法
func (c *contactService) getContactListByType(ownerID string, contactType int) ([]model.UserContact, error) {
	var contactList []model.UserContact
	res := dao.GormDB.Order("created_at DESC").Where("user_id = ? AND contact_type = ? AND status != ?", ownerID, contactType, enum.CONTACT_STATUS_DELETE).Find(&contactList)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return nil, res.Error
	}
	return contactList, nil
}

// GetUserList 获取联系人信息
// nolint:dupl
func (c *contactService) GetUserList(ownerID string) (string, []respond.MyUserListRespond, int) {
	contactList, err := c.getContactListByType(ownerID, enum.CONTACT_TYPE_USER)
	if err != nil {
		return constants.SYSTEM_ERROR, nil, -1
	}

	var userList []respond.MyUserListRespond
	for _, contact := range contactList {
		var user model.UserInfo
		res := dao.GormDB.Where("uuid = ?", contact.ContactID).First(&user)
		if res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}

		userList = append(userList, respond.MyUserListRespond{
			UserID:   user.UUID,
			UserName: user.Nickname,
			Avatar:   user.Avatar,
		})
	}

	return "获取联系人信息成功", userList, 0
}

// LoadMyJoinedGroup 获取我加入的群组信息
// nolint:dupl
func (c *contactService) LoadMyJoinedGroup(ownerID string) (string, []respond.MyGroupListRespond, int) {
	contactList, err := c.getContactListByType(ownerID, enum.CONTACT_TYPE_GROUP)
	if err != nil {
		return constants.SYSTEM_ERROR, nil, -1
	}

	var groupList []respond.MyGroupListRespond
	for _, contact := range contactList {
		var group model.GroupInfo
		res := dao.GormDB.Where("uuid = ?", contact.ContactID).First(&group)
		if res.Error != nil {
			zlog.Error(res.Error.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}

		groupList = append(groupList, respond.MyGroupListRespond{
			GroupID:   group.UUID,
			GroupName: group.Name,
			Avatar:    group.Avatar,
		})
	}

	return "获取我加入的群组信息成功", groupList, 0
}

func (c *contactService) GetContactInfo(contactID string) (string, respond.GetContactInfoRespond, int) {
	var user model.UserInfo
	res := dao.GormDB.First(&user, "uuid = ?", contactID)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return constants.SYSTEM_ERROR, respond.GetContactInfoRespond{}, -1
	}
	if user.Status == enum.USER_STATUS_DISABLE {
		zlog.Info("用户已禁用")
		return "用户已禁用", respond.GetContactInfoRespond{}, -1
	}

	return "获取联系人信息成功", respond.GetContactInfoRespond{
		ContactID:        user.UUID,
		ContactName:      user.Nickname,
		ContactAvatar:    user.Avatar,
		ContactBirthday:  user.Birthday,
		ContactEmail:     user.Email,
		ContactPhone:     user.Telephone,
		ContactGender:    user.Gender,
		ContactSignature: user.Signature,
	}, 0
}

func (c *contactService) ApplyContact(req request.ApplyContactRequest) (string, int) {

	var contact model.UserContact
	err := dao.GormDB.First(&contact, "user_id = ? AND contact_id = ? AND contact_type = ?", req.OwnerID, req.ContactID, req.ContactType).Error
	if err == nil {
		return "联系人已存在", 0
	}

	// 判断是否已申请过
	var apply model.ContactApply
	err = dao.GormDB.First(&apply, "user_id = ? AND contact_id = ? AND contact_type = ? AND status = ?", req.OwnerID, req.ContactID, req.ContactType, enum.CONTACT_APPLY_STATUS_PENDING).Error
	if err == nil {
		apply.LastApplyAt = time.Now()
		apply.Message = req.Message
		apply.Status = enum.CONTACT_APPLY_STATUS_PENDING
		err = dao.GormDB.Save(&apply).Error
		if err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, -1
		}
		return "已申请过", 0
	}

	apply = model.ContactApply{
		UUID:        random.GetUUID(),
		UserID:      req.OwnerID,
		ContactID:   req.ContactID,
		ContactType: req.ContactType,
		Status:      enum.CONTACT_APPLY_STATUS_PENDING,
		Message:     req.Message,
		LastApplyAt: time.Now(),
	}

	zlog.Infof("user contact apply: %+v", apply)
	// TODO: 群组申请展示（应该查询自己在的群组且有权限的群组）

	err = dao.GormDB.Create(&apply).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "申请成功", 0
}

func (c *contactService) GetContactApplyList(ownerID string) (string, []respond.GetContactApplyListRespond, int) {
	var applyList []model.ContactApply
	err := dao.GormDB.Where("user_id = ?", ownerID).Order("last_apply_at DESC").Find(&applyList).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	var contactApplyList []respond.GetContactApplyListRespond
	for _, apply := range applyList {
		var respond respond.GetContactApplyListRespond
		respond.ApplyID = apply.UUID
		respond.ApplyType = apply.ContactType
		respond.ApplyStatus = apply.Status
		respond.ApplyMessage = apply.Message
		respond.ApplyTime = apply.LastApplyAt

		var contactName string
		var contactAvatar string
		var contactID string

		switch apply.ContactType {
		case enum.CONTACT_TYPE_USER:
			var user model.UserInfo
			err = dao.GormDB.First(&user, "uuid = ?", apply.ContactID).Error
			if err != nil {
				zlog.Error(err.Error())
				return constants.SYSTEM_ERROR, nil, -1
			}

			contactName = user.Nickname
			contactAvatar = user.Avatar
			contactID = user.UUID
		case enum.CONTACT_TYPE_GROUP:
			var group model.GroupInfo
			err = dao.GormDB.First(&group, "uuid = ?", apply.ContactID).Error
			if err != nil {
				zlog.Error(err.Error())
				return constants.SYSTEM_ERROR, nil, -1
			}

			contactName = group.Name
			contactAvatar = group.Avatar
			contactID = group.UUID

		default:
			zlog.Error("联系人类型错误")
			return constants.SYSTEM_ERROR, nil, -1
		}

		respond.ContactName = contactName
		respond.ContactAvatar = contactAvatar
		respond.ContactID = contactID
		contactApplyList = append(contactApplyList, respond)
	}

	return "获取联系人申请列表成功", contactApplyList, 0
}

func (c *contactService) PassContactApply(applyID string) (string, int) {
	var apply model.ContactApply
	err := dao.GormDB.First(&apply, "uuid = ? AND status = ?", applyID, enum.CONTACT_APPLY_STATUS_PENDING).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 添加联系人 apply -> contact
	contact := model.UserContact{
		UserID:      apply.UserID,
		ContactID:   apply.ContactID,
		ContactType: apply.ContactType,
		Status:      enum.CONTACT_STATUS_NORMAL,
		CreatedAt:   time.Now(),
	}

	err = dao.GormDB.Create(&contact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 添加联系人 contact -> apply
	contact = model.UserContact{
		UserID:      apply.ContactID,
		ContactID:   apply.UserID,
		ContactType: apply.ContactType,
		Status:      enum.CONTACT_STATUS_NORMAL,
		CreatedAt:   time.Now(),
	}

	err = dao.GormDB.Create(&contact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	// 更新申请状态
	apply.Status = enum.CONTACT_APPLY_STATUS_AGREE
	err = dao.GormDB.Save(&apply).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "通过联系人申请成功", 0
}

func (c *contactService) RejectContactApply(applyID string) (string, int) {
	var apply model.ContactApply
	err := dao.GormDB.First(&apply, "uuid = ? AND status = ?", applyID, enum.CONTACT_APPLY_STATUS_PENDING).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	apply.Status = enum.CONTACT_APPLY_STATUS_REJECT
	err = dao.GormDB.Save(&apply).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "拒绝联系人申请成功", 0
}

// DeleteContact 删除联系人
func (c *contactService) DeleteContact(ownerID string, contactID string) (string, int) {

	err := dao.GormDB.Where("user_id = ? AND contact_id = ? AND contact_type = ?", ownerID, contactID, enum.CONTACT_TYPE_USER).Delete(&model.UserContact{}).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	err = dao.GormDB.Where("user_id = ? AND contact_id = ? AND contact_type = ?", contactID, ownerID, enum.CONTACT_TYPE_USER).Delete(&model.UserContact{}).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "删除联系人成功", 0
}

// BlackContact 拉黑联系人
func (c *contactService) BlackContact(ownerID string, contactID string) (string, int) {
	var contact model.UserContact
	err := dao.GormDB.First(&contact, "user_id = ? AND contact_id = ? AND contact_type = ?", ownerID, contactID, enum.CONTACT_TYPE_USER).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	contact.Status = enum.CONTACT_STATUS_BLACK
	err = dao.GormDB.Save(&contact).Error
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}

	return "拉黑联系人成功", 0
}
