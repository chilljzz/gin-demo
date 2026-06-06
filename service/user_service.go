package service

import (
	"errors"
	"gin-demo/model"
	"gin-demo/myerror"
	"gin-demo/repository"
	"gin-demo/request"
	"gin-demo/resopnse"
	"gin-demo/utils"

	"gorm.io/gorm"
)

func Register(req request.RegisterRequest) error {
	_, err := repository.FindUserByUsername(req.Username)
	if err == nil {
		return myerror.New(4001, "username exist")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return myerror.New(5001, "sql select error")
	}
	HashPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return myerror.New(5003, "密码加密失败")
	}
	user := &model.User{
		Username: req.Username,
		Password: HashPassword,
		Role:     "user",
	}
	if err := repository.CreateUser(user); err != nil {
		return myerror.New(5002, "create error")
	}
	return nil
}

func Login(req request.LoginRequset) (string, error) {
	user, err := repository.FindUserByUsername(req.Username)
	if err != nil {
		return "", myerror.New(4002, "username or password error")
	}
	if !utils.CheckPassword(req.Password, user.Password) {
		return "", myerror.New(4002, "username or password error")
	}
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", myerror.New(5004, "token new error")
	}
	return token, nil
}

func UpdataProfile(userID uint, req request.UpdateProfileRequest) (*model.User, error) {
	updates := map[string]interface{}{}
	if req.Username != nil {
		existUser, err := repository.FindUserByUsername(*req.Username)
		if err == nil && existUser.ID != userID {
			return nil, myerror.New(4003, "username exist")
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, myerror.New(5001, "sql select error")
		}
		updates["username"] = *&req.Username
	}

	fields := []struct {
		key   string
		value *string
	}{
		{"nickname", req.Nickname},
		{"avatar", req.Avatar},
		{"bio", req.Bio},
	}
	for _, field := range fields {
		if field.value != nil {
			updates[field.key] = *field.value
		}
	}
	if len(updates) == 0 {
		return nil, myerror.New(4000, "no data")
	}
	if err := repository.UpdateUserFields(userID, updates); err != nil {
		return nil, myerror.New(5005, "update error")
	}
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return nil, myerror.New(404, "user not exist")
	}

	return user, nil
}

// GetProfile 获取当前用户信息
// @Summary 获取当前用户信息
// @Desciption
func GetProfile(userID uint) (*model.User, error) {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return nil, myerror.New(404, "user not exist")
	}
	return user, nil
}

func UpdataPassword(userID uint, req request.UpdatePasswordRequest) error {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return myerror.New(404, "user not exist")
	}
	if !utils.CheckPassword(req.OldPassword, user.Password) {
		return myerror.New(4004, "old password error")
	}
	hashPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return myerror.New(5003, "Password encryption failed ")
	}
	if err := repository.UpdatePassword(userID, hashPassword); err != nil {
		return myerror.New(5005, "password update failed")
	}
	return nil
}

func ListUsers(req request.UserListRequest) (*resopnse.UserListResponse, error) {
	page := 1
	pageSize := 10
	if req.Page != nil {
		page = *req.Page
	}
	if req.PageSize != nil {
		pageSize = *req.PageSize
	}

	offset := (page - 1) * pageSize
	users, total, err := repository.ListUsers(offset, pageSize)
	if err != nil {
		return nil, myerror.New(5008, "list select error")
	}
	return &resopnse.UserListResponse{
		List:     users,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func DeleteUser(currentUserID uint, targetUserID uint) error {
	if currentUserID == targetUserID {
		return myerror.New(4005, "cant delete")
	}
	_, err := repository.FindUserByID(targetUserID)
	if err != nil {
		return myerror.New(404, "user exist")
	}
	if err := repository.DeleteUserByID(targetUserID); err != nil {
		return myerror.New(5009, "delete fail")
	}
	return nil
}
