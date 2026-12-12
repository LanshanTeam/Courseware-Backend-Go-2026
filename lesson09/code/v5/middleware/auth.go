package middleware

import (
	"example.com/mini-forum/util/response"
	"example.com/mini-forum/util/token"
	"github.com/gin-gonic/gin"
	"strings"
)

func Auth(signer *token.Signer) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, raw, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		id, err := signer.Verify(raw)
		if !ok || !strings.EqualFold(scheme, "Bearer") || err != nil {
			response.Fail(c, 401, 10005, "请重新登录")
			c.Abort()
			return
		}
		c.Set("user_id", id)
		c.Next()
	}
}
