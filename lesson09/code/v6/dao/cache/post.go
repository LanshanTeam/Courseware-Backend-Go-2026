package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"example.com/mini-forum/model"
	"github.com/redis/go-redis/v9"
)

var ErrMiss = errors.New("cache miss")

func postKey(id uint) string { return fmt.Sprintf("post:v1:%d", id) }

func (r *RedisClient) GetPost(ctx context.Context, id uint) (model.Post, error) {
	var post model.Post
	raw, err := r.client.Get(ctx, postKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return post, ErrMiss
	}
	if err != nil {
		return post, err
	}
	if err := json.Unmarshal(raw, &post); err != nil {
		return post, err
	}
	return post, nil
}

func (r *RedisClient) SetPost(ctx context.Context, post model.Post) error {
	raw, err := json.Marshal(post)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, postKey(post.ID), raw, 5*time.Minute).Err()
}

func (r *RedisClient) DeletePost(ctx context.Context, id uint) error {
	return r.client.Del(ctx, postKey(id)).Err()
}
