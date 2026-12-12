package service

import (
	"context"
	"errors"
	"example.com/mini-forum/dao/cache"
	"go.uber.org/zap"
	"strings"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/model"
)

var ErrEmpty = errors.New("标题和正文不能为空")
var ErrForbidden = errors.New("只能删除自己的帖子")
var ErrNoPost = mysql.ErrNoPost

type PostService struct {
	posts *mysql.PostDAO
	cache *cache.RedisClient
}

func NewPostService(posts *mysql.PostDAO, cache *cache.RedisClient) *PostService {
	return &PostService{posts, cache}
}

func (s *PostService) Create(ctx context.Context, author uint, in dto.CreatePost) (model.Post, error) {
	p := model.Post{AuthorID: author, Title: strings.TrimSpace(in.Title), Content: strings.TrimSpace(in.Content)}
	if p.Title == "" || p.Content == "" {
		return p, ErrEmpty
	}
	err := s.posts.Create(ctx, &p)
	return p, err
}
func (s *PostService) List(ctx context.Context, page, size int) ([]model.Post, error) {
	return s.posts.List(ctx, (page-1)*size, size)
}
func (s *PostService) Detail(ctx context.Context, id uint) (model.Post, error) {
	post, err := s.cache.GetPost(ctx, id)
	if err == nil {
		zap.L().Info("post.cache_hit", zap.Uint("post_id", id))
		return post, nil
	}
	if errors.Is(err, cache.ErrMiss) {
		zap.L().Info("post.cache_miss", zap.Uint("post_id", id))
	} else {
		zap.L().Warn("post.cache_read_failed", zap.Uint("post_id", id), zap.Error(err))
	}
	post, err = s.posts.Find(ctx, id)
	if err != nil {
		return post, err
	}
	if err := s.cache.SetPost(ctx, post); err != nil {
		zap.L().Warn("post.cache_fill_failed", zap.Uint("post_id", id), zap.Error(err))
	}
	return post, nil
}
func (s *PostService) Delete(ctx context.Context, id, author uint) error {
	// 用数据库记录判断归属，不信任请求体里的作者。
	p, err := s.posts.Find(ctx, id)
	if err != nil {
		return err
	}
	if p.AuthorID != author {
		return ErrForbidden
	}
	if err := s.posts.Delete(ctx, id, author); err != nil {
		return err
	}
	if err := s.cache.DeletePost(ctx, id); err != nil {
		zap.L().Warn("post.cache_delete_failed", zap.Uint("post_id", id), zap.Error(err))
	}
	return nil
}
