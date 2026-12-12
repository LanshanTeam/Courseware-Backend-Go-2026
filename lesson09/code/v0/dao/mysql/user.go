package mysql

import (
	"errors"

	"example.com/mini-forum/model"
	"gorm.io/gorm"
)

var ErrDuplicateUsername = errors.New("username already exists")

func UserExists(username string) (bool, error) {
	var count int64
	err := DB.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

func CreateUser(user *model.User) error {
	// 创建成功后，GORM 把自增主键回填到 user.ID。
	err := DB.Create(user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrDuplicateUsername
	}
	return err
}
