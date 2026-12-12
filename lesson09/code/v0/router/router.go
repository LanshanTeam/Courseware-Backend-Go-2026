package router

import (
	"example.com/mini-forum/handler"
	"github.com/gin-gonic/gin"
)

func Init() *gin.Engine {
	r := gin.Default()
	api := r.Group("/api/v1")
	auth := api.Group("/auth")
	// 路径前缀逐级拼接，完整地址为 POST /api/v1/auth/signup。
	auth.POST("/signup", handler.SignUp)
	return r
}
