package database

import (
	"aichatmgnt/internal/models"
	"fmt"
	"log"
	"math/rand"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedData 自动初始化和填充基础数据
func SeedData(db *gorm.DB) error {
	log.Println("开始初始化数据库数据...")

	// 初始化用户数据
	if err := seedUsers(db); err != nil {
		return fmt.Errorf("初始化用户数据失败: %v", err)
	}

	// 初始化系统配置
	if err := seedSystemConfigs(db); err != nil {
		return fmt.Errorf("初始化系统配置失败: %v", err)
	}

	// 初始化聊天机器人数据
	if err := seedChatbots(db); err != nil {
		return fmt.Errorf("初始化聊天机器人数据失败: %v", err)
	}

	// 初始化聊天会话数据
	if err := seedChatSessions(db); err != nil {
		return fmt.Errorf("初始化聊天会话数据失败: %v", err)
	}

	// 初始化聊天消息数据
	if err := seedChatMessages(db); err != nil {
		return fmt.Errorf("初始化聊天消息数据失败: %v", err)
	}

	// 初始化使用日志数据
	if err := seedUsageLogs(db); err != nil {
		return fmt.Errorf("初始化使用日志数据失败: %v", err)
	}

	// 初始化统计数据
	if err := seedStatistics(db); err != nil {
		return fmt.Errorf("初始化统计数据失败: %v", err)
	}

	log.Println("数据库数据初始化完成！")
	return nil
}

// checkAndSeed 检查表数据量，如果少于指定数量则填充数据
func checkAndSeed(db *gorm.DB, tableName string, minCount int, seedFunc func(*gorm.DB) error) error {
	var count int64

	// 根据不同的表使用不同的模型来计数
	switch tableName {
	case "users":
		if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
			return err
		}
	case "system_configs":
		if err := db.Model(&models.SystemConfig{}).Count(&count).Error; err != nil {
			return err
		}
	case "chatbots":
		if err := db.Model(&models.Chatbot{}).Count(&count).Error; err != nil {
			return err
		}
	case "chat_sessions":
		if err := db.Model(&models.ChatSession{}).Count(&count).Error; err != nil {
			return err
		}
	case "chat_messages":
		if err := db.Model(&models.ChatMessage{}).Count(&count).Error; err != nil {
			return err
		}
	case "chatbot_usage_logs":
		if err := db.Model(&models.ChatbotUsageLog{}).Count(&count).Error; err != nil {
			return err
		}
	case "chat_statistics":
		if err := db.Model(&models.ChatStatistics{}).Count(&count).Error; err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知的表名: %s", tableName)
	}

	if count < int64(minCount) {
		log.Printf("%s 表数据不足 (%d/%d)，开始填充数据...", tableName, count, minCount)
		return seedFunc(db)
	}

	log.Printf("%s 表数据充足 (%d 条)，跳过填充", tableName, count)
	return nil
}

// seedUsers 初始化用户数据
func seedUsers(db *gorm.DB) error {
	return checkAndSeed(db, "users", 10, func(db *gorm.DB) error {
		// 确保admin用户存在
		adminPassword, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

		adminUser := models.User{
			Username:  "admin",
			Password:  string(adminPassword),
			Email:     "admin@aichat.com",
			Phone:     "13800138000",
			Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=admin",
			Role:      "admin",
			Status:    "active",
			CreatedAt: time.Now().AddDate(-1, 0, 0),
		}

		// 使用OnConflict来避免重复插入
		if err := db.Where("username = ?", adminUser.Username).FirstOrCreate(&adminUser).Error; err != nil {
			return err
		}

		// 生成普通用户数据
		users := []models.User{
			{
				Username:  "张三",
				Password:  string(adminPassword),
				Email:     "zhangsan@example.com",
				Phone:     "13800138001",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user1",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -6, 0),
			},
			{
				Username:  "李四",
				Password:  string(adminPassword),
				Email:     "lisi@example.com",
				Phone:     "13800138002",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user2",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -3, 0),
			},
			{
				Username:  "王五",
				Password:  string(adminPassword),
				Email:     "wangwu@example.com",
				Phone:     "13800138003",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user3",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -4, 0),
			},
			{
				Username:  "赵六",
				Password:  string(adminPassword),
				Email:     "zhaoliu@example.com",
				Phone:     "13800138004",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user4",
				Role:      "user",
				Status:    "inactive",
				CreatedAt: time.Now().AddDate(0, -8, 0),
			},
			{
				Username:  "陈七",
				Password:  string(adminPassword),
				Email:     "chenqi@example.com",
				Phone:     "13800138005",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user5",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -2, 0),
			},
			{
				Username:  "刘八",
				Password:  string(adminPassword),
				Email:     "liuba@example.com",
				Phone:     "13800138006",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user6",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -5, 0),
			},
			{
				Username:  "孙九",
				Password:  string(adminPassword),
				Email:     "sunjiu@example.com",
				Phone:     "13800138007",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user7",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -1, 0),
			},
			{
				Username:  "周十",
				Password:  string(adminPassword),
				Email:     "zhoushi@example.com",
				Phone:     "13800138008",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user8",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -1, 15),
			},
			{
				Username:  "吴明",
				Password:  string(adminPassword),
				Email:     "wuming@example.com",
				Phone:     "13800138009",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user9",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -9, 0),
			},
			{
				Username:  "郑华",
				Password:  string(adminPassword),
				Email:     "zhenghua@example.com",
				Phone:     "13800138010",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user10",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -7, 0),
			},
			{
				Username:  "王芳",
				Password:  string(adminPassword),
				Email:     "wangfang@example.com",
				Phone:     "13800138011",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user11",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -2, 10),
			},
			{
				Username:  "李娜",
				Password:  string(adminPassword),
				Email:     "lina@example.com",
				Phone:     "13800138012",
				Avatar:    "https://api.dicebear.com/7.x/avataaars/svg?seed=user12",
				Role:      "user",
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, -3, 5),
			},
		}

		for _, user := range users {
			// 使用OnConflict来避免重复插入
			if err := db.Where("username = ?", user.Username).FirstOrCreate(&user).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedSystemConfigs 初始化系统配置
func seedSystemConfigs(db *gorm.DB) error {
	return checkAndSeed(db, "system_configs", 5, func(db *gorm.DB) error {
		configs := []models.SystemConfig{
			{
				ConfigKey:   "site_name",
				ConfigValue: "AI聊天管理平台",
				Description: "网站名称",
			},
			{
				ConfigKey:   "default_avatar",
				ConfigValue: "/default-avatar.png",
				Description: "默认头像",
			},
			{
				ConfigKey:   "max_tokens_per_request",
				ConfigValue: "4000",
				Description: "每次请求最大token数",
			},
			{
				ConfigKey:   "default_temperature",
				ConfigValue: "0.7",
				Description: "默认温度参数",
			},
			{
				ConfigKey:   "max_daily_requests",
				ConfigValue: "1000",
				Description: "每用户每日最大请求次数",
			},
			{
				ConfigKey:   "cost_per_token",
				ConfigValue: "0.000002",
				Description: "每个token的成本",
			},
			{
				ConfigKey:   "system_maintenance_mode",
				ConfigValue: "false",
				Description: "系统维护模式开关",
			},
			{
				ConfigKey:   "api_rate_limit",
				ConfigValue: "60",
				Description: "API每分钟请求限制",
			},
		}

		for _, config := range configs {
			if err := db.Where("config_key = ?", config.ConfigKey).FirstOrCreate(&config).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedChatbots 初始化聊天机器人数据
func seedChatbots(db *gorm.DB) error {
	return checkAndSeed(db, "chatbots", 10, func(db *gorm.DB) error {
		// 获取第一个用户ID作为创建者
		var creator models.User
		if err := db.Where("role = ?", "admin").First(&creator).Error; err != nil {
			// 如果没有admin用户，使用第一个用户
			if err := db.First(&creator).Error; err != nil {
				return fmt.Errorf("没有找到用户来创建机器人: %v", err)
			}
		}

		chatbots := []models.Chatbot{
			{
				Name:         "通用助手GPT-4",
				Description:  "基于GPT-4的通用智能助手，擅长回答各类问题和文本处理",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot1",
				Model:        "gpt-4",
				APIKey:       "sk-GPT4-1234567890",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个通用智能助手，专业、友善、乐于助人。请用清晰简洁的语言回答用户的问题。",
				Temperature:  0.7,
				MaxTokens:    4000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -1, 0),
			},
			{
				Name:         "代码专家Claude",
				Description:  "专业的编程助手，精通多种编程语言和技术栈",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot2",
				Model:        "claude-3",
				APIKey:       "sk-Claude-0987654321",
				APIURL:       "https://api.anthropic.com/v1/messages",
				SystemPrompt: "你是一个专业的编程专家，精通Python、JavaScript、Java、Go等多种编程语言。请提供代码示例和最佳实践建议。",
				Temperature:  0.5,
				MaxTokens:    3000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 25),
			},
			{
				Name:         "创意写作助手",
				Description:  "帮助用户进行创意写作、故事创作和文案策划",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot3",
				Model:        "gpt-3.5-turbo",
				APIKey:       "sk-Creative-1111111111",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个创意写作专家，擅长故事创作、文案策划和内容创意。请发挥想象力，为用户提供富有创意的写作建议。",
				Temperature:  0.8,
				MaxTokens:    3500,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 20),
			},
			{
				Name:         "英语翻译官",
				Description:  "专业的中英文翻译助手，提供准确的翻译服务",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot4",
				Model:        "gpt-3.5-turbo",
				APIKey:       "sk-Translate-2222222222",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个专业的中英文翻译专家，提供准确、自然的翻译服务。请根据语境和行业特点，提供最适合的翻译。",
				Temperature:  0.6,
				MaxTokens:    2000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 18),
			},
			{
				Name:         "数学解题大师",
				Description:  "专业的数学问题解答助手，覆盖各个数学领域",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot5",
				Model:        "gpt-4",
				APIKey:       "sk-Math-3333333333",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个数学专家，擅长代数、几何、微积分等各个数学领域。请提供详细的解题步骤和思路分析。",
				Temperature:  0.3,
				MaxTokens:    2500,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 15),
			},
			{
				Name:         "心理咨询师",
				Description:  "温和贴心的心理健康顾问，提供情感支持和建议",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot6",
				Model:        "claude-3",
				APIKey:       "sk-Psychology-4444444444",
				APIURL:       "https://api.anthropic.com/v1/messages",
				SystemPrompt: "你是一个专业的心理咨询师，温和、耐心、善于倾听。请为用户提供心理健康建议和情感支持，但不要替代专业医疗。",
				Temperature:  0.8,
				MaxTokens:    3000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 12),
			},
			{
				Name:         "商务写作助手",
				Description:  "专业的商务文案撰写和优化助手",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot7",
				Model:        "gpt-3.5-turbo",
				APIKey:       "sk-Business-5555555555",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个商务写作专家，擅长撰写商业计划书、营销文案、产品介绍等。请确保文案专业、有说服力且符合商务规范。",
				Temperature:  0.6,
				MaxTokens:    2500,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 10),
			},
			{
				Name:         "学习导师",
				Description:  "个性化学习指导助手，帮助学生制定学习计划",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot8",
				Model:        "claude-3",
				APIKey:       "sk-Education-6666666666",
				APIURL:       "https://api.anthropic.com/v1/messages",
				SystemPrompt: "你是一个学习导师，善于发现学生的学习特点，制定个性化的学习计划。请提供科学的学习方法和时间管理建议。",
				Temperature:  0.7,
				MaxTokens:    3000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 8),
			},
			{
				Name:         "营养健康顾问",
				Description:  "专业的营养和健康生活方式指导专家",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot9",
				Model:        "gpt-4",
				APIKey:       "sk-Health-7777777777",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个营养健康专家，提供科学的饮食建议和健康生活方式指导。请确保建议科学、安全，并提醒用户必要时咨询专业医生。",
				Temperature:  0.5,
				MaxTokens:    2800,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 6),
			},
			{
				Name:         "投资理财顾问",
				Description:  "专业的投资理财规划和市场分析助手",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot10",
				Model:        "claude-3",
				APIKey:       "sk-Finance-8888888888",
				APIURL:       "https://api.anthropic.com/v1/messages",
				SystemPrompt: "你是一个投资理财专家，提供市场分析、投资建议和理财规划。请提醒用户投资有风险，建议谨慎决策。",
				Temperature:  0.4,
				MaxTokens:    2500,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 5),
			},
			{
				Name:         "面试教练",
				Description:  "专业的求职面试技巧指导和模拟练习助手",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot11",
				Model:        "gpt-3.5-turbo",
				APIKey:       "sk-Interview-9999999999",
				APIURL:       "https://api.openai.com/v1/chat/completions",
				SystemPrompt: "你是一个面试专家，擅长面试技巧指导、简历优化和模拟面试。请提供实用的建议和练习方法。",
				Temperature:  0.7,
				MaxTokens:    2000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 4),
			},
			{
				Name:         "旅游规划师",
				Description:  "专业的旅行路线规划和景点推荐助手",
				Avatar:       "https://api.dicebear.com/7.x/bottts/svg?seed=bot12",
				Model:        "claude-3",
				APIKey:       "sk-Travel-1010101010",
				APIURL:       "https://api.anthropic.com/v1/messages",
				SystemPrompt: "你是一个旅游规划专家，熟悉全球各地的旅游景点和文化。请根据用户的偏好和预算，制定个性化的旅行计划。",
				Temperature:  0.8,
				MaxTokens:    3000,
				Status:       "active",
				CreatedBy:    creator.ID,
				CreatedAt:    time.Now().AddDate(0, -0, 3),
			},
		}

		for _, chatbot := range chatbots {
			if err := db.Where("name = ?", chatbot.Name).FirstOrCreate(&chatbot).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedChatSessions 初始化聊天会话数据
func seedChatSessions(db *gorm.DB) error {
	return checkAndSeed(db, "chat_sessions", 50, func(db *gorm.DB) error {
		// 获取用户和机器人
		var users []models.User
		var chatbots []models.Chatbot

		if err := db.Where("role = ?", "user").Limit(10).Find(&users).Error; err != nil {
			return err
		}

		if err := db.Where("status = ?", "active").Limit(12).Find(&chatbots).Error; err != nil {
			return err
		}

		if len(users) == 0 || len(chatbots) == 0 {
			return fmt.Errorf("没有足够的用户或机器人来创建会话")
		}

		sessions := []models.ChatSession{
			{
				Title:     "Python编程问题求助",
				UserID:    users[0].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -7),
				UpdatedAt: time.Now().AddDate(0, 0, -6),
			},
			{
				Title:     "日常英语翻译练习",
				UserID:    users[0].ID,
				ChatbotID: chatbots[3].ID, // 英语翻译官
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -5),
				UpdatedAt: time.Now().AddDate(0, 0, -4),
			},
			{
				Title:     "心理健康咨询",
				UserID:    users[1].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -1),
				UpdatedAt: time.Now().AddDate(0, 0, 0),
			},
			{
				Title:     "创意文案写作",
				UserID:    users[1].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, 0),
				UpdatedAt: time.Now().AddDate(0, 0, 0),
			},
			{
				Title:     "投资理财规划",
				UserID:    users[1].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -4),
				UpdatedAt: time.Now().AddDate(0, 0, -3),
			},
			{
				Title:     "数学题目解答",
				UserID:    users[2].ID,
				ChatbotID: chatbots[4].ID, // 数学解题大师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -10),
				UpdatedAt: time.Now().AddDate(0, 0, -9),
			},
			{
				Title:     "旅行路线规划",
				UserID:    users[2].ID,
				ChatbotID: chatbots[11].ID, // 旅游规划师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -2),
				UpdatedAt: time.Now().AddDate(0, 0, -1),
			},
			{
				Title:     "求职面试准备",
				UserID:    users[2].ID,
				ChatbotID: chatbots[10].ID, // 面试教练
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -20),
				UpdatedAt: time.Now().AddDate(0, 0, -18),
			},
			{
				Title:     "商务文案撰写",
				UserID:    users[3].ID,
				ChatbotID: chatbots[6].ID, // 商务写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -1),
				UpdatedAt: time.Now().AddDate(0, 0, 0),
			},
			{
				Title:     "营养饮食建议",
				UserID:    users[3].ID,
				ChatbotID: chatbots[8].ID, // 营养健康顾问
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -12),
				UpdatedAt: time.Now().AddDate(0, 0, -8),
			},
			{
				Title:     "学习计划制定",
				UserID:    users[4].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -4),
				UpdatedAt: time.Now().AddDate(0, 0, -3),
			},
			{
				Title:     "健身指导咨询",
				UserID:    users[5].ID,
				ChatbotID: chatbots[8].ID, // 营养健康顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -15),
				UpdatedAt: time.Now().AddDate(0, 0, -13),
			},
			// 额外的38个聊天会话
			{
				Title:     "Java多线程编程问题",
				UserID:    users[0].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -2),
				UpdatedAt: time.Now().AddDate(0, 0, -1),
			},
			{
				Title:     "日语翻译请求",
				UserID:    users[1].ID,
				ChatbotID: chatbots[3].ID, // 英语翻译官
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -3),
				UpdatedAt: time.Now().AddDate(0, 0, -2),
			},
			{
				Title:     "焦虑情绪管理",
				UserID:    users[2].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -14),
				UpdatedAt: time.Now().AddDate(0, 0, -12),
			},
			{
				Title:     "短视频脚本创作",
				UserID:    users[3].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -1),
				UpdatedAt: time.Now().AddDate(0, 0, 0),
			},
			{
				Title:     "股票投资分析",
				UserID:    users[4].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -5),
				UpdatedAt: time.Now().AddDate(0, 0, -4),
			},
			{
				Title:     "微积分难题求解",
				UserID:    users[5].ID,
				ChatbotID: chatbots[4].ID, // 数学解题大师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -25),
				UpdatedAt: time.Now().AddDate(0, 0, -23),
			},
			{
				Title:     "日本旅游攻略",
				UserID:    users[6].ID,
				ChatbotID: chatbots[11].ID, // 旅游规划师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -8),
				UpdatedAt: time.Now().AddDate(0, 0, -7),
			},
			{
				Title:     "产品经理面试准备",
				UserID:    users[7].ID,
				ChatbotID: chatbots[10].ID, // 面试教练
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -6),
				UpdatedAt: time.Now().AddDate(0, 0, -5),
			},
			{
				Title:     "市场营销策划案",
				UserID:    users[8].ID,
				ChatbotID: chatbots[6].ID, // 商务写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -2),
				UpdatedAt: time.Now().AddDate(0, 0, -1),
			},
			{
				Title:     "减肥饮食计划",
				UserID:    users[9].ID,
				ChatbotID: chatbots[8].ID, // 营养健康顾问
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -30),
				UpdatedAt: time.Now().AddDate(0, 0, -28),
			},
			{
				Title:     "雅思学习计划",
				UserID:    users[0].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -9),
				UpdatedAt: time.Now().AddDate(0, 0, -8),
			},
			{
				Title:     "React性能优化",
				UserID:    users[1].ID,
				ChatbotID: chatbots[0].ID, // 通用助手GPT-4
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -1),
				UpdatedAt: time.Now().AddDate(0, 0, 0),
			},
			{
				Title:     "品牌故事创作",
				UserID:    users[2].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -4),
				UpdatedAt: time.Now().AddDate(0, 0, -3),
			},
			{
				Title:     "基金定投策略",
				UserID:    users[3].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -18),
				UpdatedAt: time.Now().AddDate(0, 0, -16),
			},
			{
				Title:     "线性代数问题",
				UserID:    users[4].ID,
				ChatbotID: chatbots[4].ID, // 数学解题大师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -3),
				UpdatedAt: time.Now().AddDate(0, 0, -2),
			},
			{
				Title:     "职场压力缓解",
				UserID:    users[5].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -7),
				UpdatedAt: time.Now().AddDate(0, 0, -6),
			},
			{
				Title:     "企业内训方案",
				UserID:    users[6].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -22),
				UpdatedAt: time.Now().AddDate(0, 0, -20),
			},
			{
				Title:     "Go语言并发编程",
				UserID:    users[7].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -11),
				UpdatedAt: time.Now().AddDate(0, 0, -10),
			},
			{
				Title:     "德国旅游路线",
				UserID:    users[8].ID,
				ChatbotID: chatbots[11].ID, // 旅游规划师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -13),
				UpdatedAt: time.Now().AddDate(0, 0, -12),
			},
			{
				Title:     "UI设计师面试",
				UserID:    users[9].ID,
				ChatbotID: chatbots[10].ID, // 面试教练
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -16),
				UpdatedAt: time.Now().AddDate(0, 0, -15),
			},
			{
				Title:     "产品发布文案",
				UserID:    users[0].ID,
				ChatbotID: chatbots[6].ID, // 商务写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -8),
				UpdatedAt: time.Now().AddDate(0, 0, -7),
			},
			{
				Title:     "儿童营养搭配",
				UserID:    users[1].ID,
				ChatbotID: chatbots[8].ID, // 营养健康顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -5),
				UpdatedAt: time.Now().AddDate(0, 0, -4),
			},
			{
				Title:     "数据分析学习",
				UserID:    users[2].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -35),
				UpdatedAt: time.Now().AddDate(0, 0, -33),
			},
			{
				Title:     "Vue.js项目架构",
				UserID:    users[3].ID,
				ChatbotID: chatbots[0].ID, // 通用助手GPT-4
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -10),
				UpdatedAt: time.Now().AddDate(0, 0, -9),
			},
			{
				Title:     "短视频剧本创作",
				UserID:    users[4].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -6),
				UpdatedAt: time.Now().AddDate(0, 0, -5),
			},
			{
				Title:     "期货投资策略",
				UserID:    users[5].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -17),
				UpdatedAt: time.Now().AddDate(0, 0, -16),
			},
			{
				Title:     "Python数据分析",
				UserID:    users[6].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -19),
				UpdatedAt: time.Now().AddDate(0, 0, -18),
			},
			{
				Title:     "海外留学规划",
				UserID:    users[7].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -40),
				UpdatedAt: time.Now().AddDate(0, 0, -38),
			},
			{
				Title:     "抑郁情绪疏导",
				UserID:    users[8].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -12),
				UpdatedAt: time.Now().AddDate(0, 0, -11),
			},
			{
				Title:     "概率统计题目",
				UserID:    users[9].ID,
				ChatbotID: chatbots[4].ID, // 数学解题大师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -21),
				UpdatedAt: time.Now().AddDate(0, 0, -20),
			},
			{
				Title:     "创业者面试技巧",
				UserID:    users[0].ID,
				ChatbotID: chatbots[10].ID, // 面试教练
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -14),
				UpdatedAt: time.Now().AddDate(0, 0, -13),
			},
			{
				Title:     "法国旅游攻略",
				UserID:    users[1].ID,
				ChatbotID: chatbots[11].ID, // 旅游规划师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -28),
				UpdatedAt: time.Now().AddDate(0, 0, -26),
			},
			{
				Title:     "商业计划书撰写",
				UserID:    users[2].ID,
				ChatbotID: chatbots[6].ID, // 商务写作助手
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -9),
				UpdatedAt: time.Now().AddDate(0, 0, -8),
			},
			{
				Title:     "运动健身计划",
				UserID:    users[3].ID,
				ChatbotID: chatbots[8].ID, // 营养健康顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -20),
				UpdatedAt: time.Now().AddDate(0, 0, -19),
			},
			{
				Title:     "JavaScript异步编程",
				UserID:    users[4].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -24),
				UpdatedAt: time.Now().AddDate(0, 0, -23),
			},
			{
				Title:     "小说写作技巧",
				UserID:    users[5].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -32),
				UpdatedAt: time.Now().AddDate(0, 0, -30),
			},
			{
				Title:     "保险理财规划",
				UserID:    users[6].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -26),
				UpdatedAt: time.Now().AddDate(0, 0, -25),
			},
			{
				Title:     "程序员面试准备",
				UserID:    users[7].ID,
				ChatbotID: chatbots[10].ID, // 面试教练
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -29),
				UpdatedAt: time.Now().AddDate(0, 0, -28),
			},
			{
				Title:     "算法题目解答",
				UserID:    users[8].ID,
				ChatbotID: chatbots[4].ID, // 数学解题大师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -27),
				UpdatedAt: time.Now().AddDate(0, 0, -26),
			},
			{
				Title:     "婚姻情感咨询",
				UserID:    users[9].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -45),
				UpdatedAt: time.Now().AddDate(0, 0, -43),
			},
			{
				Title:     "专升本备考计划",
				UserID:    users[0].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -31),
				UpdatedAt: time.Now().AddDate(0, 0, -30),
			},
			{
				Title:     "新西兰自驾游",
				UserID:    users[1].ID,
				ChatbotID: chatbots[11].ID, // 旅游规划师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -33),
				UpdatedAt: time.Now().AddDate(0, 0, -32),
			},
			{
				Title:     "Kubernetes学习",
				UserID:    users[2].ID,
				ChatbotID: chatbots[0].ID, // 通用助手GPT-4
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -34),
				UpdatedAt: time.Now().AddDate(0, 0, -33),
			},
			{
				Title:     "抖音短视频创作",
				UserID:    users[3].ID,
				ChatbotID: chatbots[2].ID, // 创意写作助手
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -36),
				UpdatedAt: time.Now().AddDate(0, 0, -34),
			},
			{
				Title:     "退休金规划咨询",
				UserID:    users[4].ID,
				ChatbotID: chatbots[9].ID, // 投资理财顾问
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -38),
				UpdatedAt: time.Now().AddDate(0, 0, -37),
			},
			{
				Title:     "高考志愿填报",
				UserID:    users[5].ID,
				ChatbotID: chatbots[7].ID, // 学习导师
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -39),
				UpdatedAt: time.Now().AddDate(0, 0, -38),
			},
			{
				Title:     "Python爬虫开发",
				UserID:    users[6].ID,
				ChatbotID: chatbots[1].ID, // 代码专家Claude
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -41),
				UpdatedAt: time.Now().AddDate(0, 0, -40),
			},
			{
				Title:     "亲子关系咨询",
				UserID:    users[7].ID,
				ChatbotID: chatbots[5].ID, // 心理咨询师
				Status:    "archived",
				CreatedAt: time.Now().AddDate(0, 0, -42),
				UpdatedAt: time.Now().AddDate(0, 0, -40),
			},
			{
				Title:     "SAT考试备考",
				UserID:    users[8].ID,
				ChatbotID: chatbots[3].ID, // 英语翻译官
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -43),
				UpdatedAt: time.Now().AddDate(0, 0, -42),
			},
			{
				Title:     "微服务架构设计",
				UserID:    users[9].ID,
				ChatbotID: chatbots[0].ID, // 通用助手GPT-4
				Status:    "active",
				CreatedAt: time.Now().AddDate(0, 0, -44),
				UpdatedAt: time.Now().AddDate(0, 0, -43),
			},
		}

		for _, session := range sessions {
			if err := db.Where("title = ? AND user_id = ?", session.Title, session.UserID).FirstOrCreate(&session).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedChatMessages 初始化聊天消息数据
func seedChatMessages(db *gorm.DB) error {
	return checkAndSeed(db, "chat_messages", 50, func(db *gorm.DB) error {
		// 获取会话
		var sessions []models.ChatSession
		if err := db.Limit(50).Find(&sessions).Error; err != nil {
			return err
		}

		if len(sessions) == 0 {
			return fmt.Errorf("没有找到会话来创建消息")
		}

		messages := []models.ChatMessage{
			// Python编程问题求助
			{
				SessionID:  sessions[0].ID,
				UserID:     sessions[0].UserID,
				ChatbotID:  sessions[0].ChatbotID,
				MessageType: "user",
				Content:    "你好，我想请教一个Python编程问题。请问如何在Python中实现一个链表数据结构？",
				TokensUsed: 45,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -7),
			},
			{
				SessionID:  sessions[0].ID,
				UserID:     sessions[0].UserID,
				ChatbotID:  sessions[0].ChatbotID,
				MessageType: "bot",
				Content:    "你好！很高兴为你解答Python编程问题。在Python中实现链表可以通过创建一个Node类和LinkedList类来完成。我来为你提供一个完整的示例：\n\nclass Node:\n    def __init__(self, data=None):\n        self.data = data\n        self.next = None\n\nclass LinkedList:\n    def __init__(self):\n        self.head = None",
				TokensUsed: 280,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -7).Add(30 * time.Second),
			},

			// 日常英语翻译练习
			{
				SessionID:  sessions[1].ID,
				UserID:     sessions[1].UserID,
				ChatbotID:  sessions[1].ChatbotID,
				MessageType: "user",
				Content:    "请帮我翻译这句话：\"今天天气很好，我们去公园散步吧。\"",
				TokensUsed: 42,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -5),
			},
			{
				SessionID:  sessions[1].ID,
				UserID:     sessions[1].UserID,
				ChatbotID:  sessions[1].ChatbotID,
				MessageType: "bot",
				Content:    "这句话的英文翻译是：\"The weather is very nice today, let's go for a walk in the park.\"\n\n你也可以说：\"It's a beautiful day today, shall we take a stroll in the park?\n\n两种表达都很自然，第一种更口语化一些。",
				TokensUsed: 145,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -5).Add(15 * time.Second),
			},

			// 心理健康咨询
			{
				SessionID:  sessions[2].ID,
				UserID:     sessions[2].UserID,
				ChatbotID:  sessions[2].ChatbotID,
				MessageType: "user",
				Content:    "最近工作压力很大，经常失眠，有什么缓解压力的方法吗？",
				TokensUsed: 39,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1),
			},
			{
				SessionID:  sessions[2].ID,
				UserID:     sessions[2].UserID,
				ChatbotID:  sessions[2].ChatbotID,
				MessageType: "bot",
				Content:    "理解你的困扰，工作压力确实会影响睡眠。以下是一些科学的缓解方法：\n\n## 立即可以尝试的方法\n\n**1. 深呼吸练习（4-7-8方法）**\n- 吸气4秒，屏住呼吸7秒，呼气8秒\n- 每天练习5-10分钟\n\n**2. 渐进式肌肉放松**\n- 从脚趾开始，逐个部位紧张再放松\n- 有助于身体和心理同步放松",
				TokensUsed: 480,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1).Add(40 * time.Second),
			},

			// 创意文案写作
			{
				SessionID:  sessions[3].ID,
				UserID:     sessions[3].UserID,
				ChatbotID:  sessions[3].ChatbotID,
				MessageType: "user",
				Content:    "我需要为一个新开的咖啡馆写宣传文案，风格要温馨又有文艺气息，能帮我写几个版本吗？",
				TokensUsed: 54,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, 0).Add(-6 * time.Hour),
			},
			{
				SessionID:  sessions[3].ID,
				UserID:     sessions[3].UserID,
				ChatbotID:  sessions[3].ChatbotID,
				MessageType: "bot",
				Content:    "当然可以！为你的咖啡馆创作几个不同风格的文案版本：\n\n## 版本1：温馨治愈风\n\n\"在这个匆忙的城市里，总有一盏灯为你而亮。\n\n☕ 手冲咖啡的香气，配上精心烘焙的糕点\n📚 书架上的好书，等你慢慢翻阅\n🎵 轻柔的音乐，让时光慢下来\"",
				TokensUsed: 580,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, 0).Add(-6 * time.Hour).Add(45 * time.Second),
			},

			// 投资理财规划
			{
				SessionID:  sessions[4].ID,
				UserID:     sessions[4].UserID,
				ChatbotID:  sessions[4].ChatbotID,
				MessageType: "user",
				Content:    "我30岁，月薪1万，有10万存款，想要开始投资理财，请问有什么建议吗？",
				TokensUsed: 48,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -4),
			},
			{
				SessionID:  sessions[4].ID,
				UserID:     sessions[4].UserID,
				ChatbotID:  sessions[4].ChatbotID,
				MessageType: "bot",
				Content:    "30岁是理财的黄金年龄，为你提供一个系统性的投资规划建议：\n\n## 财务状况分析\n- 月收入：10,000元\n- 现有存款：100,000元\n- 年龄：30岁（投资期长，风险承受能力中等）\n\n## 投资配置建议\n\n### 1. 紧急备用金（3-6个月生活费）\n- 金额：20,000-30,000元",
				TokensUsed: 650,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -4).Add(50 * time.Second),
			},

			// 数学题目解答
			{
				SessionID:  sessions[5].ID,
				UserID:     sessions[5].UserID,
				ChatbotID:  sessions[5].ChatbotID,
				MessageType: "user",
				Content:    "请帮我解这道数学题：求函数f(x) = x³ - 6x² + 11x - 6的根",
				TokensUsed: 42,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -10),
			},
			{
				SessionID:  sessions[5].ID,
				UserID:     sessions[5].UserID,
				ChatbotID:  sessions[5].ChatbotID,
				MessageType: "bot",
				Content:    "我来为你详细解答这道三次方程的题目。\n\n## 题目：求函数f(x) = x³ - 6x² + 11x - 6的根\n\n### 方法一：因式分解法\n**步骤1：寻找有理根**\n根据有理根定理，可能的有理根为常数项因数：±1, ±2, ±3, ±6",
				TokensUsed: 380,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -10).Add(30 * time.Second),
			},

			// Java多线程编程问题会话
			{
				SessionID:  sessions[12].ID,
				UserID:     sessions[12].UserID,
				ChatbotID:  sessions[12].ChatbotID,
				MessageType: "user",
				Content:    "请问Java中synchronized和ReentrantLock有什么区别？什么时候应该使用哪个？",
				TokensUsed: 48,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -2),
			},
			{
				SessionID:  sessions[12].ID,
				UserID:     sessions[12].UserID,
				ChatbotID:  sessions[12].ChatbotID,
				MessageType: "bot",
				Content:    "很好的问题！synchronized和ReentrantLock都是Java中用于实现线程同步的机制，但它们有一些重要区别：\n\n## 主要区别\n\n### 1. 实现方式\n- **synchronized**: Java关键字，JVM层面实现\n- **ReentrantLock**: API层面，需要手动lock/unlock\n\n### 2. 功能特性\n- **ReentrantLock**提供更多功能：\n  - 可中断的锁获取\n  - 可设置超时的锁获取\n  - 公平锁选项",
				TokensUsed: 420,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -2).Add(25 * time.Second),
			},

			// 日语翻译请求会话
			{
				SessionID:  sessions[13].ID,
				UserID:     sessions[13].UserID,
				ChatbotID:  sessions[13].ChatbotID,
				MessageType: "user",
				Content:    "请把\"ありがとう\"翻译成中文，并解释一下它的使用场合。",
				TokensUsed: 38,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -3),
			},
			{
				SessionID:  sessions[13].ID,
				UserID:     sessions[13].UserID,
				ChatbotID:  sessions[13].ChatbotID,
				MessageType: "bot",
				Content:    "\"ありがとう\"翻译成中文是\"谢谢\"。这是日语中最常用的表达感谢的方式。\n\n## 使用场合\n\n### 1. 对不同的人使用\n- **ありがとう**: 对朋友、同辈\n- **ありがとうございます**: 对长辈、上司、陌生人（更礼貌）\n- **どうもありがとうございます**: 更正式的表达\n\n### 2. 常见使用场景\n- 收到礼物时\n- 得到帮助时\n- 服务人员为你服务时",
				TokensUsed: 320,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -3).Add(18 * time.Second),
			},

			// 焦虑情绪管理会话
			{
				SessionID:  sessions[14].ID,
				UserID:     sessions[14].UserID,
				ChatbotID:  sessions[14].ChatbotID,
				MessageType: "user",
				Content:    "最近总是担心未来，控制不住地想各种不好的事情，这算焦虑吗？",
				TokensUsed: 45,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -14),
			},
			{
				SessionID:  sessions[14].ID,
				UserID:     sessions[14].UserID,
				ChatbotID:  sessions[14].ChatbotID,
				MessageType: "bot",
				Content:    "你描述的情况确实可能是焦虑的表现。对未来过度担忧、反复想象负面情景是焦虑的常见症状。\n\n## 焦虑的常见表现\n- 持续的担忧和不安\n- 难以控制的负面想法\n- 身体症状：心悸、出汗、颤抖\n- 回避某些情境\n- 影响日常生活\n\n## 建议的应对策略\n\n### 认知重构技术\n1. **识别焦虑想法**：记录下具体的担忧\n2. **质疑证据**：这个担忧有多大可能性成真？",
				TokensUsed: 520,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -14).Add(45 * time.Second),
			},

			// 短视频脚本创作会话
			{
				SessionID:  sessions[15].ID,
				UserID:     sessions[15].UserID,
				ChatbotID:  sessions[15].ChatbotID,
				MessageType: "user",
				Content:    "我需要创作一个30秒的抖音短视频脚本，主题是\"早起的好处\"，要求有趣又能引起共鸣。",
				TokensUsed: 52,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1),
			},
			{
				SessionID:  sessions[15].ID,
				UserID:     sessions[15].UserID,
				ChatbotID:  sessions[15].ChatbotID,
				MessageType: "bot",
				Content:    "为你创作一个30秒的抖音短视频脚本：\n\n## 《早起的人生赢家》30秒脚本\n\n**0-5秒 开头（音乐响起）**\n【画面】闹钟响，一只手伸出来按掉\n**文案**：\"按掉闹钟的那一刻，我就输了...\"\n\n**6-15秒 对比展现**\n【画面A】8点起床，匆忙上班\n**文案**：\"普通人的生活模式\"\n【画面B】6点起床，从容生活\n**文案**：\"高手的秘密武器\"",
				TokensUsed: 480,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1).Add(38 * time.Second),
			},

			// 股票投资分析会话
			{
				SessionID:  sessions[16].ID,
				UserID:     sessions[16].UserID,
				ChatbotID:  sessions[16].ChatbotID,
				MessageType: "user",
				Content:    "我想了解一下如何分析一支股票的基本面，需要关注哪些关键指标？",
				TokensUsed: 46,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -5),
			},
			{
				SessionID:  sessions[16].ID,
				UserID:     sessions[16].UserID,
				ChatbotID:  sessions[16].ChatbotID,
				MessageType: "bot",
				Content:    "股票基本面分析需要从多个维度综合评估，以下是关键指标：\n\n## 财务指标\n\n### 盈利能力指标\n- **市盈率（P/E）**：股价/每股收益，15-25倍较为合理\n- **净资产收益率（ROE）**：>15%为优秀\n- **毛利率**：体现产品竞争力，持续稳定增长为佳\n\n### 偿债能力指标\n- **资产负债率**：<70%较为安全\n- **流动比率**：>1.5表示流动性良好",
				TokensUsed: 550,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -5).Add(52 * time.Second),
			},

			// 微积分难题求解会话
			{
				SessionID:  sessions[17].ID,
				UserID:     sessions[17].UserID,
				ChatbotID:  sessions[17].ChatbotID,
				MessageType: "user",
				Content:    "求极限：lim(x→0) sin(x)/x = ? 请详细解释证明过程。",
				TokensUsed: 40,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -25),
			},
			{
				SessionID:  sessions[17].ID,
				UserID:     sessions[17].UserID,
				ChatbotID:  sessions[17].ChatbotID,
				MessageType: "bot",
				Content:    "这个经典极限问题有两种证明方法：\n\n## 题目：lim(x→0) sin(x)/x = 1\n\n### 方法一：几何证明\n利用单位圆中的扇形面积关系：\n- 当x>0且很小时：sin(x) < x < tan(x)\n- 即：sin(x) < x < sin(x)/cos(x)\n- 得出：cos(x) < sin(x)/x < 1\n- 当x→0时，cos(x)→1，由夹逼定理得极限为1",
				TokensUsed: 380,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -25).Add(35 * time.Second),
			},

			// 日本旅游攻略会话
			{
				SessionID:  sessions[18].ID,
				UserID:     sessions[18].UserID,
				ChatbotID:  sessions[18].ChatbotID,
				MessageType: "user",
				Content:    "计划去日本旅游7天，预算1万人民币，求推荐路线和注意事项。",
				TokensUsed: 44,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -8),
			},
			{
				SessionID:  sessions[18].ID,
				UserID:     sessions[18].UserID,
				ChatbotID:  sessions[18].ChatbotID,
				MessageType: "bot",
				Content:    "为你规划一个7天日本关西经典路线，预算1万完全可以实现！\n\n## 推荐路线：东京-京都-大阪\n\n### 第1-3天：东京\n- **住宿**：浅草或上野区域经济酒店\n- **景点**：浅草寺、东京塔、原宿、新宿\n- **预算**：4000元（住宿+交通+门票+餐饮）\n\n### 第4-5天：京都\n- **交通**：新干线（约800元）\n- **住宿**：京都站附近\n- **景点**：清水寺、金阁寺、伏见稻荷",
				TokensUsed: 580,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -8).Add(42 * time.Second),
			},

			// React性能优化会话
			{
				SessionID:  sessions[20].ID,
				UserID:     sessions[20].UserID,
				ChatbotID:  sessions[20].ChatbotID,
				MessageType: "user",
				Content:    "React应用运行很慢，特别是在列表渲染时，有什么优化建议吗？",
				TokensUsed: 47,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1),
			},
			{
				SessionID:  sessions[20].ID,
				UserID:     sessions[20].UserID,
				ChatbotID:  sessions[20].ChatbotID,
				MessageType: "bot",
				Content:    "React性能优化主要从以下几个方面入手：\n\n## 1. 组件优化\n\n### 使用React.memo()\n```jsx\nconst ExpensiveComponent = React.memo(function ExpensiveComponent({ data }) {\n  return <div>{/* 复杂渲染逻辑 */}</div>\n});\n```\n\n### 使用useMemo和useCallback\n```jsx\nconst memoizedValue = useMemo(() => computeExpensiveValue(a, b), [a, b]);\nconst memoizedCallback = useCallback(() => {\n  doSomething(a, b);\n}, [a, b]);\n```",
				TokensUsed: 480,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -1).Add(40 * time.Second),
			},

			// 品牌故事创作会话
			{
				SessionID:  sessions[21].ID,
				UserID:     sessions[21].UserID,
				ChatbotID:  sessions[21].ChatbotID,
				MessageType: "user",
				Content:    "我有一个咖啡品牌，名字叫\"晨曦咖啡\"，需要一个感人的品牌故事。",
				TokensUsed: 43,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -4),
			},
			{
				SessionID:  sessions[21].ID,
				UserID:     sessions[21].UserID,
				ChatbotID:  sessions[21].ChatbotID,
				MessageType: "bot",
				Content:    "为\"晨曦咖啡\"创作一个感人品牌故事：\n\n## 晨曦咖啡的故事\n\n### 缘起\n三年前，我还是一个在大城市打拼的普通白领。每天清晨5点，当城市还在沉睡时，我总会被街角那家小咖啡店的香味唤醒。那是我一天中最宁静的时刻。\n\n### 转折\n一次偶然的机会，我认识了那家店的老板老王。他告诉我，每天凌晨3点就开始烘焙咖啡豆，\"因为新鲜的咖啡需要时间来沉淀，就像人生一样。\"",
				TokensUsed: 520,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -4).Add(38 * time.Second),
			},

			// 线性代数问题会话
			{
				SessionID:  sessions[23].ID,
				UserID:     sessions[23].UserID,
				ChatbotID:  sessions[23].ChatbotID,
				MessageType: "user",
				Content:    "如何求解矩阵的特征值和特征向量？请用一个具体的例子说明。",
				TokensUsed: 44,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -3),
			},
			{
				SessionID:  sessions[23].ID,
				UserID:     sessions[23].UserID,
				ChatbotID:  sessions[23].ChatbotID,
				MessageType: "bot",
				Content:    "我来用一个2×2矩阵的例子详细说明求解过程：\n\n## 求解特征值和特征向量\n\n### 例题：求矩阵A的特征值和特征向量\n```\nA = [4  1]\n    [2  3]\n```\n\n### 步骤1：求解特征值\n特征方程：|A - λI| = 0\n```\n|4-λ  1  | = (4-λ)(3-λ) - 2 = 0\n|2   3-λ |\n```\n展开：(4-λ)(3-λ) - 2 = 0\nλ² - 7λ + 12 - 2 = 0\nλ² - 7λ + 10 = 0",
				TokensUsed: 420,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -3).Add(45 * time.Second),
			},

			// 职场压力缓解会话
			{
				SessionID:  sessions[24].ID,
				UserID:     sessions[24].UserID,
				ChatbotID:  sessions[24].ChatbotID,
				MessageType: "user",
				Content:    "工作任务压力大，经常加班到深夜，身心俱疲，不知道该怎么办。",
				TokensUsed: 46,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -7),
			},
			{
				SessionID:  sessions[24].ID,
				UserID:     sessions[24].UserID,
				ChatbotID:  sessions[24].ChatbotID,
				MessageType: "bot",
				Content:    "我完全理解你的感受。职场压力和过度工作确实会对身心造成很大影响。让我们系统地来解决这个问题：\n\n## 立即行动方案\n\n### 1. 设定工作边界\n- **制定下班时间**：严格执行，不轻易加班\n- **学会说\"不\"**：合理评估自己的工作能力\n- **优先级排序**：重要紧急的工作优先处理\n\n### 2. 建立解压习惯\n- **运动解压**：每天30分钟有氧运动",
				TokensUsed: 460,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -7).Add(50 * time.Second),
			},

			// Go语言并发编程会话
			{
				SessionID:  sessions[25].ID,
				UserID:     sessions[25].UserID,
				ChatbotID:  sessions[25].ChatbotID,
				MessageType: "user",
				Content:    "Go语言的goroutine和channel相比传统的线程有什么优势？",
				TokensUsed: 42,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -11),
			},
			{
				SessionID:  sessions[25].ID,
				UserID:     sessions[25].UserID,
				ChatbotID:  sessions[25].ChatbotID,
				MessageType: "bot",
				Content:    "Go语言的并发模型相比传统线程有以下显著优势：\n\n## Goroutine vs 传统线程\n\n### 1. 内存占用\n- **Goroutine**: 初始栈大小仅2KB，可动态增长\n- **传统线程**: 栈大小通常1-8MB，固定大小\n\n### 2. 创建和销毁成本\n- **Goroutine**: 创建成本极低，可以轻松创建数万个\n- **传统线程**: 创建成本高，通常只能创建数百个\n\n### 3. 调度机制\n- **Goroutine**: 用户态调度，M:N模型",
				TokensUsed: 380,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -11).Add(32 * time.Second),
			},

			// Vue.js项目架构会话
			{
				SessionID:  sessions[30].ID,
				UserID:     sessions[30].UserID,
				ChatbotID:  sessions[30].ChatbotID,
				MessageType: "user",
				Content:    "大型Vue.js项目应该如何组织目录结构？有什么最佳实践吗？",
				TokensUsed: 46,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -10),
			},
			{
				SessionID:  sessions[30].ID,
				UserID:     sessions[30].UserID,
				ChatbotID:  sessions[30].ChatbotID,
				MessageType: "bot",
				Content:    "大型Vue.js项目的目录结构设计对可维护性至关重要。推荐以下结构：\n\n## 推荐的目录结构\n\n```\nsrc/\n├── assets/          # 静态资源\n├── components/      # 公共组件\n│   ├── common/     # 通用组件\n│   └── business/   # 业务组件\n├── views/          # 页面组件\n│   ├── home/\n│   └── user/\n├── router/         # 路由配置\n├── store/          # Vuex状态管理\n│   ├── modules/\n│   └── index.js",
				TokensUsed: 450,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -10).Add(38 * time.Second),
			},

			// Python数据分析会话
			{
				SessionID:  sessions[35].ID,
				UserID:     sessions[35].UserID,
				ChatbotID:  sessions[35].ChatbotID,
				MessageType: "user",
				Content:    "我想学习Python数据分析，应该从哪些库开始学起？有什么学习路径推荐吗？",
				TokensUsed: 48,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -19),
			},
			{
				SessionID:  sessions[35].ID,
				UserID:     sessions[35].UserID,
				ChatbotID:  sessions[35].ChatbotID,
				MessageType: "bot",
				Content:    "Python数据分析有一个完整的技术栈，建议按以下路径学习：\n\n## 学习路径：从基础到高级\n\n### 第一阶段：基础库（2-3周）\n1. **NumPy** - 数值计算基础\n   - 数组操作、数学函数\n   - 必须掌握的核心概念\n\n2. **Pandas** - 数据处理主力\n   - DataFrame/Series数据结构\n   - 数据清洗、转换、聚合\n   - 文件读写操作\n\n### 第二阶段：可视化（1-2周）\n3. **Matplotlib** - 基础绘图库",
				TokensUsed: 520,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -19).Add(48 * time.Second),
			},

			// SAT考试备考会话
			{
				SessionID:  sessions[47].ID,
				UserID:     sessions[47].UserID,
				ChatbotID:  sessions[47].ChatbotID,
				MessageType: "user",
				Content:    "SAT阅读部分分数总是提不上去，有什么提高的技巧吗？",
				TokensUsed: 42,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -43),
			},
			{
				SessionID:  sessions[47].ID,
				UserID:     sessions[47].UserID,
				ChatbotID:  sessions[47].ChatbotID,
				MessageType: "bot",
				Content:    "SAT阅读部分确实是中国学生的难点，但通过系统训练可以显著提升：\n\n## 阅读提升策略\n\n### 1. 词汇基础\n- **学术词汇**：重点掌握Barron 3500词汇\n- **上下文猜词**：通过词根词缀和语境推断\n\n### 2. 阅读技巧\n- **主动阅读法**：边读边做笔记，标记重点\n- **结构分析法**：快速识别文章结构和论证逻辑\n- **时间分配**：每篇文章控制在12-13分钟",
				TokensUsed: 460,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -43).Add(40 * time.Second),
			},

			// 微服务架构设计会话
			{
				SessionID:  sessions[48].ID,
				UserID:     sessions[48].UserID,
				ChatbotID:  sessions[48].ChatbotID,
				MessageType: "user",
				Content:    "如何设计一个高可用的微服务架构？需要考虑哪些关键因素？",
				TokensUsed: 44,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -44),
			},
			{
				SessionID:  sessions[48].ID,
				UserID:     sessions[48].UserID,
				ChatbotID:  sessions[48].ChatbotID,
				MessageType: "bot",
				Content:    "设计高可用微服务架构需要从多个维度考虑：\n\n## 关键设计原则\n\n### 1. 服务拆分原则\n- **单一职责**：每个服务专注一个业务领域\n- **边界清晰**：通过DDD（领域驱动设计）划分\n- **数据独立**：每个服务独立的数据库\n\n### 2. 容错设计\n- **熔断机制**：Hystrix、Sentinel等\n- **限流保护**：API网关层面限流\n- **降级策略**：核心功能优先保障\n\n### 3. 数据一致性\n- **最终一致性**：通过事件驱动实现",
				TokensUsed: 480,
				IsRead:     true,
				CreatedAt:  time.Now().AddDate(0, 0, -44).Add(45 * time.Second),
			},
		}

		for _, message := range messages {
			if err := db.Create(&message).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedUsageLogs 初始化使用日志数据
func seedUsageLogs(db *gorm.DB) error {
	return checkAndSeed(db, "chatbot_usage_logs", 10, func(db *gorm.DB) error {
		// 获取消息数据来创建日志
		var messages []models.ChatMessage
		if err := db.Limit(15).Find(&messages).Error; err != nil {
			return err
		}

		if len(messages) == 0 {
			return fmt.Errorf("没有找到消息来创建使用日志")
		}

		logs := []models.ChatbotUsageLog{
			{
				ChatbotID:    messages[0].ChatbotID,
				UserID:       messages[0].UserID,
				SessionID:    &messages[0].SessionID,
				MessageID:    &messages[0].ID,
				Action:       "message",
				Request:      messages[0].Content,
				Response:     "Python编程问题解答",
				TokensUsed:   messages[0].TokensUsed,
				Cost:         0.002,
				Status:       "success",
				ResponseTime: 850,
				IPAddress:    "192.168.1.100",
				UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
				CreatedAt:    messages[0].CreatedAt,
			},
			{
				ChatbotID:    messages[2].ChatbotID,
				UserID:       messages[2].UserID,
				SessionID:    &messages[2].SessionID,
				MessageID:    &messages[2].ID,
				Action:       "message",
				Request:      messages[2].Content,
				Response:     "英语翻译服务",
				TokensUsed:   messages[2].TokensUsed,
				Cost:         0.001,
				Status:       "success",
				ResponseTime: 750,
				IPAddress:    "192.168.1.100",
				UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
				CreatedAt:    messages[2].CreatedAt,
			},
			{
				ChatbotID:    messages[4].ChatbotID,
				UserID:       messages[4].UserID,
				SessionID:    &messages[4].SessionID,
				MessageID:    &messages[4].ID,
				Action:       "message",
				Request:      messages[4].Content,
				Response:     "心理健康建议",
				TokensUsed:   messages[4].TokensUsed,
				Cost:         0.002,
				Status:       "success",
				ResponseTime: 1100,
				IPAddress:    "192.168.1.101",
				UserAgent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				CreatedAt:    messages[4].CreatedAt,
			},
			{
				ChatbotID:    messages[6].ChatbotID,
				UserID:       messages[6].UserID,
				SessionID:    &messages[6].SessionID,
				MessageID:    &messages[6].ID,
				Action:       "message",
				Request:      messages[6].Content,
				Response:     "创意文案写作",
				TokensUsed:   messages[6].TokensUsed,
				Cost:         0.003,
				Status:       "success",
				ResponseTime: 1450,
				IPAddress:    "192.168.1.101",
				UserAgent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				CreatedAt:    messages[6].CreatedAt,
			},
			{
				ChatbotID:    messages[8].ChatbotID,
				UserID:       messages[8].UserID,
				SessionID:    &messages[8].SessionID,
				MessageID:    &messages[8].ID,
				Action:       "message",
				Request:      messages[8].Content,
				Response:     "投资理财规划",
				TokensUsed:   messages[8].TokensUsed,
				Cost:         0.003,
				Status:       "success",
				ResponseTime: 1580,
				IPAddress:    "192.168.1.101",
				UserAgent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				CreatedAt:    messages[8].CreatedAt,
			},
			{
				ChatbotID:    messages[10].ChatbotID,
				UserID:       messages[10].UserID,
				SessionID:    &messages[10].SessionID,
				MessageID:    &messages[10].ID,
				Action:       "message",
				Request:      messages[10].Content,
				Response:     "数学题目解答",
				TokensUsed:   messages[10].TokensUsed,
				Cost:         0.002,
				Status:       "success",
				ResponseTime: 890,
				IPAddress:    "192.168.1.102",
				UserAgent:    "Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15",
				CreatedAt:    messages[10].CreatedAt,
			},
			{
				ChatbotID:    1, // 通用助手
				UserID:       2,
				Action:       "message",
				Request:      "日常问候",
				Response:     "你好！我是AI助手，有什么可以帮助你的吗？",
				TokensUsed:   25,
				Cost:         0.001,
				Status:       "success",
				ResponseTime: 650,
				IPAddress:    "192.168.1.100",
				UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
				CreatedAt:    time.Now().AddDate(0, 0, -6),
			},
			{
				ChatbotID:    5, // 心理咨询师
				UserID:       3,
				Action:       "message",
				Request:      "感到焦虑",
				Response:     "我理解你的感受。焦虑是一种常见的情绪反应...",
				TokensUsed:   30,
				Cost:         0.002,
				Status:       "success",
				ResponseTime: 890,
				IPAddress:    "192.168.1.101",
				UserAgent:    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
				CreatedAt:    time.Now().AddDate(0, 0, -8),
			},
			{
				ChatbotID:    10, // 面试教练
				UserID:       4,
				Action:       "message",
				Request:      "模拟面试",
				Response:     "好的，让我们开始模拟面试。首先请你做个自我介绍...",
				TokensUsed:   35,
				Cost:         0.002,
				Status:       "success",
				ResponseTime: 1100,
				IPAddress:    "192.168.1.102",
				UserAgent:    "Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15",
				CreatedAt:    time.Now().AddDate(0, 0, -3),
			},
			{
				ChatbotID:    12, // 旅游规划师
				UserID:       5,
				Action:       "message",
				Request:      "旅游推荐",
				Response:     "欧洲旅游路线推荐：东欧五国、西欧经典路线、北欧极光之旅等...",
				TokensUsed:   40,
				Cost:         0.003,
				Status:       "success",
				ResponseTime: 980,
				IPAddress:    "192.168.1.103",
				UserAgent:    "Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36",
				CreatedAt:    time.Now().AddDate(0, 0, -7),
			},
			{
				ChatbotID:    2, // 代码专家，添加一个错误日志示例
				UserID:       6,
				Action:       "message",
				Request:      "复杂的代码问题",
				Response:     "[API TIMEOUT]",
				TokensUsed:   25,
				Cost:         0.000,
				Status:       "timeout",
				ResponseTime: 0,
				IPAddress:    "192.168.1.104",
				UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
				CreatedAt:    time.Now().AddDate(0, 0, 0).Add(-30 * time.Minute),
			},
		}

		for _, log := range logs {
			if err := db.Create(&log).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// seedStatistics 初始化统计数据
func seedStatistics(db *gorm.DB) error {
	return checkAndSeed(db, "chat_statistics", 10, func(db *gorm.DB) error {
		// 获取用户和机器人ID来创建统计数据
		var users []models.User
		var chatbots []models.Chatbot

		db.Limit(10).Find(&users)
		db.Limit(12).Find(&chatbots)

		statistics := []models.ChatStatistics{
			// 今天的统计数据
			{
				UserID:         &users[0].ID,
				ChatbotID:      &chatbots[1].ID,
				StatDate:       time.Now(),
				TotalMessages:  8,
				UserMessages:   4,
				BotMessages:    4,
				TotalTokens:    320,
				TotalCost:      0.012,
				TotalSessions:  3,
				ActiveSessions: 2,
			},
			{
				UserID:         &users[1].ID,
				ChatbotID:      &chatbots[5].ID,
				StatDate:       time.Now(),
				TotalMessages:  10,
				UserMessages:   5,
				BotMessages:    5,
				TotalTokens:    450,
				TotalCost:      0.018,
				TotalSessions:  4,
				ActiveSessions: 3,
			},
			{
				UserID:         &users[1].ID,
				ChatbotID:      &chatbots[2].ID,
				StatDate:       time.Now(),
				TotalMessages:  6,
				UserMessages:   3,
				BotMessages:    3,
				TotalTokens:    280,
				TotalCost:      0.011,
				TotalSessions:  2,
				ActiveSessions: 2,
			},
			{
				UserID:         nil, // 全局统计
				ChatbotID:      nil,
				StatDate:       time.Now(),
				TotalMessages:  156,
				UserMessages:   78,
				BotMessages:    78,
				TotalTokens:    3880,
				TotalCost:      0.148,
				TotalSessions:  50,
				ActiveSessions: 35,
			},

			// 昨天的统计数据
			{
				UserID:         &users[0].ID,
				ChatbotID:      &chatbots[0].ID,
				StatDate:       time.Now().AddDate(0, 0, -1),
				TotalMessages:  12,
				UserMessages:   6,
				BotMessages:    6,
				TotalTokens:    580,
				TotalCost:      0.022,
				TotalSessions:  5,
				ActiveSessions: 4,
			},
			{
				UserID:         &users[2].ID,
				ChatbotID:      &chatbots[4].ID,
				StatDate:       time.Now().AddDate(0, 0, -1),
				TotalMessages:  6,
				UserMessages:   3,
				BotMessages:    3,
				TotalTokens:    280,
				TotalCost:      0.011,
				TotalSessions:  2,
				ActiveSessions: 1,
			},
			{
				UserID:         nil, // 全局统计
				ChatbotID:      nil,
				StatDate:       time.Now().AddDate(0, 0, -1),
				TotalMessages:  180,
				UserMessages:   90,
				BotMessages:    90,
				TotalTokens:    4520,
				TotalCost:      0.174,
				TotalSessions:  60,
				ActiveSessions: 42,
			},

			// 一周前的统计数据
			{
				UserID:         &users[0].ID,
				ChatbotID:      &chatbots[1].ID,
				StatDate:       time.Now().AddDate(0, 0, -7),
				TotalMessages:  15,
				UserMessages:   8,
				BotMessages:    7,
				TotalTokens:    750,
				TotalCost:      0.028,
				TotalSessions:  6,
				ActiveSessions: 5,
			},
			{
				UserID:         &users[1].ID,
				ChatbotID:      &chatbots[5].ID,
				StatDate:       time.Now().AddDate(0, 0, -7),
				TotalMessages:  12,
				UserMessages:   6,
				BotMessages:    6,
				TotalTokens:    650,
				TotalCost:      0.025,
				TotalSessions:  5,
				ActiveSessions: 4,
			},
			{
				UserID:         nil, // 全局统计
				ChatbotID:      nil,
				StatDate:       time.Now().AddDate(0, 0, -7),
				TotalMessages:  220,
				UserMessages:   110,
				BotMessages:    110,
				TotalTokens:    8500,
				TotalCost:      0.325,
				TotalSessions:  80,
				ActiveSessions: 58,
			},

			// 一个月前的统计数据
			{
				UserID:         &users[0].ID,
				ChatbotID:      &chatbots[1].ID,
				StatDate:       time.Now().AddDate(0, -1, 0),
				TotalMessages:  20,
				UserMessages:   10,
				BotMessages:    10,
				TotalTokens:    980,
				TotalCost:      0.037,
				TotalSessions:  8,
				ActiveSessions: 6,
			},
			{
				UserID:         nil, // 全局统计
				ChatbotID:      nil,
				StatDate:       time.Now().AddDate(0, -1, 0),
				TotalMessages:  280,
				UserMessages:   140,
				BotMessages:    140,
				TotalTokens:    12000,
				TotalCost:      0.456,
				TotalSessions:  100,
				ActiveSessions: 72,
			},
		}

		for _, stat := range statistics {
			// 检查是否已存在相同的统计记录
			var existingStat models.ChatStatistics
			condition := map[string]interface{}{
				"stat_date": stat.StatDate,
			}
			if stat.UserID != nil {
				condition["user_id"] = *stat.UserID
			} else {
				condition["user_id"] = nil
			}
			if stat.ChatbotID != nil {
				condition["chatbot_id"] = *stat.ChatbotID
			} else {
				condition["chatbot_id"] = nil
			}

			if err := db.Where(condition).First(&existingStat).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					// 不存在则创建
					if err := db.Create(&stat).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			}
		}

		return nil
	})
}

// 生成随机数据的辅助函数
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func randomEmail() string {
	return randomString(8) + "@example.com"
}

func randomPhone() string {
	return "138" + randomString(8)
}