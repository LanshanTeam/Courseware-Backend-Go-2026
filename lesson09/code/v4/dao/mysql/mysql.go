package mysql

import (
	"example.com/mini-forum/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true,                                  // 将重复键等错误转换为 GORM 定义的错误。
		Logger:         logger.Default.LogMode(logger.Silent), // 避免把带参数的 SQL 打到演示屏幕上。
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&model.User{}, &model.Post{}); err != nil {
		return nil, err
	}
	return db, nil
}
