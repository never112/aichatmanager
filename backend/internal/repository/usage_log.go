package repository

import (
	"aichatmgnt/internal/models"
	"time"

	"gorm.io/gorm"
)

type UsageLogRepository struct {
	db *gorm.DB
}

func NewUsageLogRepository(db *gorm.DB) *UsageLogRepository {
	return &UsageLogRepository{db: db}
}

func (r *UsageLogRepository) Create(log *models.ChatbotUsageLog) error {
	return r.db.Create(log).Error
}

func (r *UsageLogRepository) GetByID(id uint) (*models.ChatbotUsageLog, error) {
	var log models.ChatbotUsageLog
	err := r.db.Preload("Chatbot").Preload("User").First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *UsageLogRepository) List(page, pageSize int, chatbotID, userID *uint, startDate, endDate *time.Time) ([]models.ChatbotUsageLog, int64, error) {
	var logs []models.ChatbotUsageLog
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.ChatbotUsageLog{}).Preload("Chatbot").Preload("User")

	if chatbotID != nil {
		query = query.Where("chatbot_id = ?", *chatbotID)
	}
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if startDate != nil {
		query = query.Where("created_at >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", *endDate)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

func (r *UsageLogRepository) GetChatbotUsageStats(chatbotID uint, startDate, endDate time.Time) (map[string]interface{}, error) {
	var result struct {
		TotalRequests int64   `json:"total_requests"`
		TotalTokens   int64   `json:"total_tokens"`
		TotalCost     float64 `json:"total_cost"`
		SuccessCount  int64   `json:"success_count"`
		ErrorCount    int64   `json:"error_count"`
	}

	query := r.db.Model(&models.ChatbotUsageLog{}).Where("chatbot_id = ? AND created_at BETWEEN ? AND ?", chatbotID, startDate, endDate)

	err := query.Select("COUNT(*) as total_requests, SUM(tokens_used) as total_tokens, SUM(cost) as total_cost").Scan(&result).Error
	if err != nil {
		return nil, err
	}

	err = query.Where("status = ?", "success").Count(&result.SuccessCount).Error
	if err != nil {
		return nil, err
	}

	err = query.Where("status = ?", "error").Count(&result.ErrorCount).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_requests": result.TotalRequests,
		"total_tokens":   result.TotalTokens,
		"total_cost":     result.TotalCost,
		"success_count":  result.SuccessCount,
		"error_count":    result.ErrorCount,
	}, nil
}