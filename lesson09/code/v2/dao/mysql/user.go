package mysql

import (
	"errors"

	"example.com/mini-forum/model"
	"gorm.io/gorm"
)

var ErrDuplicateUsername = errors.New("username already exists")

type UserDAO struct{ db *gorm.DB }

func NewUserDAO(db *gorm.DB) *UserDAO { return &UserDAO{db: db} }

func (d *UserDAO) UserExists(username string) (bool, error) {
	var count int64
	err := d.db.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

func (d *UserDAO) CreateUser(user *model.User) error {
	// 创建成功后，GORM 把自增主键回填到 user.ID。
	err := d.db.Create(user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrDuplicateUsername
	}
	return err
}
