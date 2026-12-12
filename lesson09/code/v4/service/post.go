package service

import (
	"context"
	"errors"
	"strings"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/model"
)

var ErrEmpty = errors.New("标题和正文不能为空")
var ErrForbidden = errors.New("只能删除自己的帖子")
var ErrNoPost = mysql.ErrNoPost

type PostService struct{ posts *mysql.PostDAO }

func NewPostService(posts *mysql.PostDAO) *PostService { return &PostService{posts} }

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
	return s.posts.Find(ctx, id)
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
	return s.posts.Delete(ctx, id, author)
}
