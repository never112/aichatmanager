package main

import (
	"aichatmgnt/config"
	"aichatmgnt/internal/handler"
	"aichatmgnt/internal/middleware"
	"aichatmgnt/internal/repository"
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/database"
	"aichatmgnt/pkg/logger"
	"aichatmgnt/routes"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	cfg := config.LoadConfig()

	// 初始化日志
	logger.InitLogger(cfg.Server.Mode)

	// 初始化数据库
	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 初始化Gin
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()

	// 添加中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS(cfg.CORS))

	// 初始化仓储层
	userRepo := repository.NewUserRepository(db)
	chatbotRepo := repository.NewChatbotRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	messageRepo := repository.NewMessageRepository(db)
	usageLogRepo := repository.NewUsageLogRepository(db)
	statisticsRepo := repository.NewStatisticsRepository(db)
	configRepo := repository.NewConfigRepository(db)

	// 初始化服务层
	userService := service.NewUserService(userRepo, cfg.JWT)
	chatbotService := service.NewChatbotService(chatbotRepo)
	sessionService := service.NewSessionService(sessionRepo, messageRepo)
	messageService := service.NewMessageService(messageRepo)
	usageLogService := service.NewUsageLogService(usageLogRepo)
	statisticsService := service.NewStatisticsService(statisticsRepo)
	configService := service.NewConfigService(configRepo)

	// 初始化处理器
	userHandler := handler.NewUserHandler(userService)
	chatbotHandler := handler.NewChatbotHandler(chatbotService)
	sessionHandler := handler.NewSessionHandler(sessionService)
	messageHandler := handler.NewMessageHandler(messageService)
	usageLogHandler := handler.NewUsageLogHandler(usageLogService)
	statisticsHandler := handler.NewStatisticsHandler(statisticsService)
	configHandler := handler.NewConfigHandler(configService)

	// 注册路由
	routes.SetupRoutes(r, &routes.Handlers{
		User:       userHandler,
		Chatbot:    chatbotHandler,
		Session:    sessionHandler,
		Message:    messageHandler,
		UsageLog:   usageLogHandler,
		Statistics: statisticsHandler,
		Config:     configHandler,
	})

	// 启动服务器
	log.Printf("Server starting on port %d", cfg.Server.Port)
	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}