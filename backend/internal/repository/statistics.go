package repository

import (
	"aichatmgnt/internal/models"
	"time"

	"gorm.io/gorm"
)

type StatisticsRepository struct {
	db *gorm.DB
}

func NewStatisticsRepository(db *gorm.DB) *StatisticsRepository {
	return &StatisticsRepository{db: db}
}

func (r *StatisticsRepository) Create(stats *models.ChatStatistics) error {
	return r.db.Create(stats).Error
}

func (r *StatisticsRepository) Update(stats *models.ChatStatistics) error {
	return r.db.Save(stats).Error
}

func (r *StatisticsRepository) GetByDateRange(userID, chatbotID *uint, startDate, endDate time.Time) ([]models.ChatStatistics, error) {
	var stats []models.ChatStatistics
	query := r.db.Model(&models.ChatStatistics{}).Preload("User").Preload("Chatbot")

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if chatbotID != nil {
		query = query.Where("chatbot_id = ?", *chatbotID)
	}

	err := query.Where("stat_date BETWEEN ? AND ?", startDate, endDate).Order("stat_date DESC").Find(&stats).Error
	return stats, err
}

func (r *StatisticsRepository) GetDailyStats(date time.Time) (*models.ChatStatistics, error) {
	var stats models.ChatStatistics
	err := r.db.Where("stat_date = ? AND user_id IS NULL AND chatbot_id IS NULL", date).First(&stats).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *StatisticsRepository) GetMonthlyStats(year, month int, userID, chatbotID *uint) ([]models.ChatStatistics, error) {
	var stats []models.ChatStatistics
	query := r.db.Model(&models.ChatStatistics{}).Preload("User").Preload("Chatbot").
		Where("YEAR(stat_date) = ? AND MONTH(stat_date) = ?", year, month)

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if chatbotID != nil {
		query = query.Where("chatbot_id = ?", *chatbotID)
	}

	err := query.Order("stat_date DESC").Find(&stats).Error
	return stats, err
}

func (r *StatisticsRepository) GetTopUsersByMessages(limit int, startDate, endDate time.Time) ([]models.User, int64, error) {
	var results []struct {
		UserID        uint   `json:"user_id"`
		Username      string `json:"username"`
		TotalMessages int64  `json:"total_messages"`
	}

	query := r.db.Table("chat_statistics").
		Select("user_id, users.username, SUM(total_messages) as total_messages").
		Joins("LEFT JOIN users ON users.id = chat_statistics.user_id").
		Where("chat_statistics.stat_date BETWEEN ? AND ? AND user_id IS NOT NULL", startDate, endDate).
		Group("user_id, users.username").
		Order("total_messages DESC").
		Limit(limit)

	err := query.Find(&results).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取总数
	var total int64
	err = r.db.Model(&models.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 转换为用户模型
    users := make([]models.User, len(results))
    for i, result := range results {
        users[i] = models.User{
            ID:       int64(result.UserID),
            Username: result.Username,
        }
    }

	return users, total, nil
}

func (r *StatisticsRepository) GetTopChatbotsByUsage(limit int, startDate, endDate time.Time) ([]models.Chatbot, int64, error) {
	var results []struct {
		ChatbotID  uint    `json:"chatbot_id"`
		Name       string  `json:"name"`
		TotalUsage float64 `json:"total_usage"`
	}

	query := r.db.Table("chat_statistics").
		Select("chatbot_id, chatbots.name, SUM(total_tokens) as total_usage").
		Joins("LEFT JOIN chatbots ON chatbots.id = chat_statistics.chatbot_id").
		Where("chat_statistics.stat_date BETWEEN ? AND ? AND chatbot_id IS NOT NULL", startDate, endDate).
		Group("chatbot_id, chatbots.name").
		Order("total_usage DESC").
		Limit(limit)

	err := query.Find(&results).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取总数
	var total int64
	err = r.db.Model(&models.Chatbot{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 转换为机器人模型
    chatbots := make([]models.Chatbot, len(results))
    for i, result := range results {
        chatbots[i] = models.Chatbot{
            ID:   int64(result.ChatbotID),
            Name: result.Name,
        }
    }

	return chatbots, total, nil
}