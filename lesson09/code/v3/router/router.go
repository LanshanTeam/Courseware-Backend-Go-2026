package router

import (
	"example.com/mini-forum/handler"
	"example.com/mini-forum/middleware"
	"github.com/gin-gonic/gin"
)

func Init(h *handler.UserHandler, a *handler.AuthHandler) *gin.Engine {
	r := gin.New()
	r.Use(middleware.AccessLog, gin.Recovery())
	r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
	api := r.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/signup", h.SignUp)
	auth.POST("/login", a.Login)
	auth.POST("/refresh", a.Refresh)
	auth.POST("/logout", a.Logout)
	return r
}
