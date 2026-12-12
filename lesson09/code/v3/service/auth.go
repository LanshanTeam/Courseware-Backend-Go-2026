package service

import (
	"context"
	"errors"

	"example.com/mini-forum/dao/cache"
	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/util/password"
	"example.com/mini-forum/util/token"
)

var ErrCredentials = errors.New("用户名或密码错误")
var ErrSessionUnavailable = errors.New("会话暂时不可用")
var ErrRefresh = cache.ErrInvalidRefresh

type AuthService struct {
	users    *mysql.UserDAO
	sessions *cache.RedisClient
	signer   *token.Signer
}

func NewAuthService(users *mysql.UserDAO, sessions *cache.RedisClient, signer *token.Signer) *AuthService {
	return &AuthService{users, sessions, signer}
}

func (s *AuthService) Login(ctx context.Context, in dto.Credentials) (dto.Pair, error) {
	user, err := s.users.Find(in.Username)
	if errors.Is(err, mysql.ErrUserMissing) {
		return dto.Pair{}, ErrCredentials
	}
	if err != nil {
		return dto.Pair{}, err
	}
	if len(in.Password) > password.MaxBytes || password.Compare(user.PasswordHash, in.Password) != nil {
		return dto.Pair{}, ErrCredentials
	}

	pair, err := s.issue(user.ID, token.Refresh())
	if err != nil {
		return dto.Pair{}, err
	}
	if err = s.sessions.Save(ctx, pair.Refresh, user.ID); err != nil {
		return dto.Pair{}, ErrSessionUnavailable
	}
	return pair, nil
}

func (s *AuthService) issue(id uint, refresh string) (dto.Pair, error) {
	access, err := s.signer.Access(id)
	return dto.Pair{Access: access, Refresh: refresh}, err
}

func (s *AuthService) Refresh(ctx context.Context, old string) (dto.Pair, error) {
	next := token.Refresh()
	id, err := s.sessions.Rotate(ctx, old, next)
	if errors.Is(err, ErrRefresh) {
		return dto.Pair{}, ErrRefresh
	}
	if err != nil {
		return dto.Pair{}, ErrSessionUnavailable
	}
	return s.issue(id, next)
}

func (s *AuthService) Logout(ctx context.Context, raw string) error {
	if err := s.sessions.Revoke(ctx, raw); err != nil {
		return ErrSessionUnavailable
	}
	return nil
}
