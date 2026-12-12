package mysql

import (
	"context"
	"errors"

	"example.com/mini-forum/model"
	"gorm.io/gorm"
)

type PostDAO struct{ db *gorm.DB }

func NewPostDAO(db *gorm.DB) *PostDAO { return &PostDAO{db} }

var ErrNoPost = errors.New("帖子不存在")

func (d *PostDAO) Create(ctx context.Context, p *model.Post) error {
	return d.db.WithContext(ctx).Create(p).Error
}
func (d *PostDAO) Find(ctx context.Context, id uint) (model.Post, error) {
	var p model.Post
	err := d.db.WithContext(ctx).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, ErrNoPost
	}
	return p, err
}
func (d *PostDAO) List(ctx context.Context, offset, size int) ([]model.Post, error) {
	list := make([]model.Post, 0)
	err := d.db.WithContext(ctx).Order("created_at DESC, id DESC").Offset(offset).Limit(size).Find(&list).Error
	return list, err
}
func (d *PostDAO) Delete(ctx context.Context, id, author uint) error {
	result := d.db.WithContext(ctx).Where("id = ? AND author_id = ?", id, author).Delete(&model.Post{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNoPost
	}
	return nil
}
