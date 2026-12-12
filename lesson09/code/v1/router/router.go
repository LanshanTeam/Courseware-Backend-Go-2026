package router

import (
	"example.com/mini-forum/handler"
	"github.com/gin-gonic/gin"
)

func Init(h *handler.UserHandler) *gin.Engine {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
	api := r.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/signup", h.SignUp)
	return r
}
