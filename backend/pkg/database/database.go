package database

import (
	"aichatmgnt/config"
	"aichatmgnt/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=%s",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
		cfg.ParseTime,
		cfg.Loc,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// 自动迁移数据库表
	if err := db.AutoMigrate(
		&models.User{},
		&models.Chatbot{},
		&models.ChatSession{},
		&models.ChatMessage{},
		&models.ChatbotUsageLog{},
		&models.ChatStatistics{},
		&models.SystemConfig{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %v", err)
	}

	// 初始化基础数据
	if err := SeedData(db); err != nil {
		log.Printf("Warning: Failed to seed initial data: %v", err)
		// 不返回错误，允许程序继续运行，只是没有初始化数据
	}

	log.Println("Database connection established successfully")
	return db, nil
}