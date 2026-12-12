package cache

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"
)

const refreshTTL = 7 * 24 * time.Hour

var ErrInvalidRefresh = errors.New("刷新凭证无效")

// 键中只保留随机凭证的摘要，值是用户 ID。
func sessionKey(token string) string {
	return fmt.Sprintf("forum:session:%x", sha256.Sum256([]byte(token)))
}

func (r *RedisClient) Save(ctx context.Context, token string, id uint) error {
	return r.client.Set(ctx, sessionKey(token), id, refreshTTL).Err()
}

// 服务使用单实例 Redis。校验、登记新摘要、删除旧摘要在同一段 Lua 中执行。
const rotateScript = `
local uid = redis.call("GET", KEYS[1])
if not uid then return 0 end
redis.call("SET", KEYS[2], uid, "EX", ARGV[1])
redis.call("DEL", KEYS[1])
return tonumber(uid)
`

func (r *RedisClient) Rotate(ctx context.Context, old, next string) (uint, error) {
	keys := []string{sessionKey(old), sessionKey(next)}
	id, err := r.client.Eval(ctx, rotateScript, keys, int(refreshTTL.Seconds())).Int64()
	if err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, ErrInvalidRefresh
	}
	return uint(id), nil
}

func (r *RedisClient) Revoke(ctx context.Context, token string) error {
	return r.client.Del(ctx, sessionKey(token)).Err()
}
