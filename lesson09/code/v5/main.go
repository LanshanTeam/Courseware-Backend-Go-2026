package main

import (
	"context"
	"example.com/mini-forum/config"
	"example.com/mini-forum/dao/cache"
	"example.com/mini-forum/middleware"
	"example.com/mini-forum/util/logger"
	"example.com/mini-forum/util/token"
	"go.uber.org/zap"
	"log"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/handler"
	"example.com/mini-forum/router"
	"example.com/mini-forum/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 启动时从数据层向上组装。请求到达后，调用顺序正好相反。
func buildRouter(db *gorm.DB, redis *cache.RedisClient, signer *token.Signer) *gin.Engine {
	users := mysql.NewUserDAO(db)
	svc := service.NewUserService(users)
	h := handler.NewUserHandler(svc)
	auth := handler.NewAuthHandler(service.NewAuthService(users, redis, signer))
	postSvc := service.NewPostService(mysql.NewPostDAO(db), redis)
	return router.Init(h, auth, handler.NewPostHandler(postSvc), middleware.Auth(signer))
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	l, err := logger.Init(cfg.Level)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Sync()
	db, err := mysql.Init(cfg.DSN)
	if err != nil {
		log.Fatal("初始化数据库失败，请检查连接配置")
	}
	redis := cache.New(cfg.RedisAddr)
	defer redis.Close()
	if err := redis.Ping(context.Background()); err != nil {
		log.Fatal("无法连接 Redis")
	}
	signer := token.New(cfg.Secret)
	l.Info("forum.start", zap.String("addr", cfg.Addr))
	if err := buildRouter(db, redis, signer).Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
