package mysql

import (
	"example.com/mini-forum/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// V0 先使用包级变量，V1 再对比构造函数注入。
var DB *gorm.DB

func Init(dsn string) error {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true,                                  // 将重复键等错误转换为 GORM 定义的错误。
		Logger:         logger.Default.LogMode(logger.Silent), // 避免把带参数的 SQL 打到演示屏幕上。
	})
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		return err
	}
	DB = db
	return nil
}
