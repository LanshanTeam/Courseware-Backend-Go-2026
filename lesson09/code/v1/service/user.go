package service

import (
	"errors"
	"fmt"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/model"
	"example.com/mini-forum/util/password"
)

var ErrUsernameTaken = errors.New("用户名已被占用")

type UserService struct{ users *mysql.UserDAO }

func NewUserService(users *mysql.UserDAO) *UserService { return &UserService{users: users} }

func (s *UserService) SignUp(req dto.SignUpRequest) (dto.SignUpResponse, error) {
	exists, err := s.users.UserExists(req.Username)
	if err != nil {
		return dto.SignUpResponse{}, fmt.Errorf("check username: %w", err)
	}
	if exists {
		return dto.SignUpResponse{}, ErrUsernameTaken
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return dto.SignUpResponse{}, fmt.Errorf("hash password: %w", err)
	}
	user := model.User{Username: req.Username, PasswordHash: hash}

	// 两次请求可能同时通过查重，最终由唯一索引保证只写入一条。
	err = s.users.CreateUser(&user)
	if errors.Is(err, mysql.ErrDuplicateUsername) {
		return dto.SignUpResponse{}, ErrUsernameTaken
	}
	if err != nil {
		return dto.SignUpResponse{}, fmt.Errorf("create user: %w", err)
	}
	return dto.SignUpResponse{ID: user.ID, Username: user.Username}, nil
}
