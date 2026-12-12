package main

import (
	"log"
	"os"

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
	dsn := os.Getenv("FORUM_DSN")
	if dsn == "" {
		log.Fatal("请按 README 设置 FORUM_DSN")
	}
	db, err := mysql.Init(dsn)
	if err != nil {
		log.Fatal("初始化数据库失败，请检查连接配置")
	}
	if err := buildRouter(db).Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
