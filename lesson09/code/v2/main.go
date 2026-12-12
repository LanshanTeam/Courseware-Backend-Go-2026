package main

import (
	"example.com/mini-forum/config"
	"example.com/mini-forum/util/logger"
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
func buildRouter(db *gorm.DB) *gin.Engine {
	users := mysql.NewUserDAO(db)
	svc := service.NewUserService(users)
	h := handler.NewUserHandler(svc)
	return router.Init(h)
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
	l.Info("forum.start", zap.String("addr", cfg.Addr))
	if err := buildRouter(db).Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
