package main

import (
	"log"
	"os"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/router"
)

func main() {
	// 本版只从环境变量取连接信息，后续再引入 Viper。
	dsn := os.Getenv("FORUM_DSN")
	if dsn == "" {
		log.Fatal("请先按 README 设置 FORUM_DSN")
	}
	if err := mysql.Init(dsn); err != nil {
		log.Fatal("初始化数据库失败，请检查连接参数和数据库状态")
	}
	// 课堂示例只监听本机，避免把未完成的服务发布到公网。
	if err := router.Init().Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
