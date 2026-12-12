package router

import (
	"example.com/mini-forum/handler"
	"example.com/mini-forum/middleware"
	"github.com/gin-gonic/gin"
)

func Init(h *handler.UserHandler, a *handler.AuthHandler, postHandler *handler.PostHandler, authMiddleware gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(middleware.AccessLog, gin.Recovery())
	r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
	api := r.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/signup", h.SignUp)
	auth.POST("/login", a.Login)
	auth.POST("/refresh", a.Refresh)
	auth.POST("/logout", a.Logout)
	posts := api.Group("/posts")
	posts.GET("", postHandler.List)
	posts.GET("/:id", postHandler.Detail)
	private := posts.Group("", authMiddleware)
	private.POST("", postHandler.Create)
	private.DELETE("/:id", postHandler.Delete)
	return r
}
