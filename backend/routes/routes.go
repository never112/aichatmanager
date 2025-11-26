package routes

import (
	"aichatmgnt/internal/handler"
	"aichatmgnt/internal/middleware"
	"aichatmgnt/config"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	User       *handler.UserHandler
	Chatbot    *handler.ChatbotHandler
	Session    *handler.SessionHandler
	Message    *handler.MessageHandler
	UsageLog   *handler.UsageLogHandler
	Statistics *handler.StatisticsHandler
	Config     *handler.ConfigHandler
}

func SetupRoutes(r *gin.Engine, h *Handlers) {
	// 初始化配置
	cfg := config.LoadConfig()

	// 公开路由
	public := r.Group("/api/v1")
	{
		// 认证相关
		auth := public.Group("/auth")
		{
			auth.POST("/login", h.User.Login)
			auth.POST("/register", h.User.Register)
		}

		// 配置相关
		configGroup := public.Group("/config")
		{
			configGroup.GET("", h.Config.ListConfigs)
			configGroup.GET("/:key", h.Config.GetConfigByKey)
		}

		// 获取活跃机器人列表（无需认证）
		public.GET("/chatbots/active", h.Chatbot.GetActiveChatbots)
	}

	// 需要认证的路由
	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
	{
		// 用户相关
		user := protected.Group("/user")
		{
			user.GET("/profile", h.User.GetProfile)
			user.PUT("/profile", h.User.UpdateProfile)
			user.PUT("/password", h.User.ChangePassword)
		}

		// 聊天机器人相关
		chatbot := protected.Group("/chatbots")
		{
			chatbot.POST("", h.Chatbot.CreateChatbot)
			chatbot.GET("", h.Chatbot.ListChatbots)
			chatbot.GET("/:id", h.Chatbot.GetChatbotByID)
			chatbot.PUT("/:id", h.Chatbot.UpdateChatbot)
			chatbot.DELETE("/:id", h.Chatbot.DeleteChatbot)
		}

		// 聊天会话相关
		session := protected.Group("/sessions")
		{
			session.POST("", h.Session.CreateSession)
			session.GET("", h.Session.ListSessions)
			session.GET("/my", h.Session.GetUserSessions)
			session.GET("/:id", h.Session.GetSessionByID)
			session.GET("/:id/messages", h.Session.GetSessionWithMessages)
			session.PUT("/:id", h.Session.UpdateSession)
			session.DELETE("/:id", h.Session.DeleteSession)
			session.PUT("/:id/read", h.Message.MarkSessionAsRead)
		}

		// 聊天消息相关
		message := protected.Group("/messages")
		{
			message.POST("", h.Message.CreateMessage)
			message.GET("", h.Message.ListMessages)
			message.GET("/:id", h.Message.GetMessageByID)
			message.PUT("/:id/read", h.Message.MarkMessageAsRead)
			message.GET("/unread/count", h.Message.GetUserUnreadCount)
		}

		// 统计分析相关
		statistics := protected.Group("/statistics")
		{
			statistics.GET("/date-range", h.Statistics.GetStatisticsByDateRange)
			statistics.GET("/monthly/:year/:month", h.Statistics.GetMonthlyStats)
			statistics.GET("/top/users", h.Statistics.GetTopUsersByMessages)
			statistics.GET("/top/chatbots", h.Statistics.GetTopChatbotsByUsage)
		}
	}

	// 管理员路由
	admin := protected.Group("/admin")
	admin.Use(middleware.AdminAuth())
	{
		// 管理员用户管理
		adminUsers := admin.Group("/users")
		{
			adminUsers.GET("", h.User.ListUsers)
			adminUsers.GET("/:id", h.User.GetUserByID)
			adminUsers.PUT("/:id", h.User.UpdateUser)
			adminUsers.DELETE("/:id", h.User.DeleteUser)
		}

		// 管理员使用记录
		adminUsageLogs := admin.Group("/usage-logs")
		{
			adminUsageLogs.GET("", h.UsageLog.ListUsageLogs)
			adminUsageLogs.GET("/:id", h.UsageLog.GetUsageLogByID)
			adminUsageLogs.GET("/chatbot/:id/stats", h.UsageLog.GetChatbotUsageStats)
		}

		// 管理员配置管理
		adminConfig := admin.Group("/config")
		{
			adminConfig.POST("", h.Config.UpsertConfig)
			adminConfig.PUT("/:key", h.Config.UpdateConfig)
			adminConfig.DELETE("/:key", h.Config.UpsertConfig) // 可以复用UpsertConfig来处理删除逻辑
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "AI聊天管理平台运行正常",
		})
	})
}