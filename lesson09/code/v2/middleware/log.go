package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 只记录路由模板、请求编号和状态，不采集请求正文、凭证或查询参数。
func AccessLog(c *gin.Context) {
	var b [8]byte
	rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	c.Set("request_id", id)
	c.Header("X-Request-ID", id)
	zap.L().Debug("http.start", zap.String("request_id", id))
	c.Next()
	zap.L().Info("http.request", zap.String("request_id", id), zap.String("method", c.Request.Method),
		zap.String("route", c.FullPath()), zap.Int("status", c.Writer.Status()))
}
