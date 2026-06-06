package repository

import (
	"gin-demo/config"
	"gin-demo/model"
)

func CreateUser(user *model.User) error {
	return config.DB.Create(user).Error
}

func FindUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := config.DB.Where("username=?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func FindUserByID(id uint) (*model.User, error) {
	var user model.User

	err := config.DB.Where("id=?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUsername(userID uint, username string) error {
	return config.DB.Model(&model.User{}).
		Where("id=?", userID).
		Update("username", username).Error
}

func UpdatePassword(userID uint, password string) error {
	return config.DB.Model(&model.User{}).
		Where("id = ?", userID).
		Update("password", password).Error
}

func UpdateUserFields(userID uint, updates map[string]interface{}) error {
	return config.DB.Model(&model.User{}).
		Where("id=?", userID).
		Updates(updates).Error
}

func ListUsers(offset int, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	err := config.DB.Model(&model.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = config.DB.
		Offset(offset).
		Limit(limit).
		Order("id desc").
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func DeleteUserByID(id uint) error {
	return config.DB.Delete(&model.User{}, id).Error
}
