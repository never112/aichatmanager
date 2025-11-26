package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
	"time"
)

type UsageLogService struct {
	repo *repository.UsageLogRepository
}

func NewUsageLogService(repo *repository.UsageLogRepository) *UsageLogService {
	return &UsageLogService{repo: repo}
}

func (s *UsageLogService) Create(log *models.ChatbotUsageLog) error {
	err := s.repo.Create(log)
	if err != nil {
		return errors.New("创建使用记录失败")
	}
	return nil
}

func (s *UsageLogService) GetByID(id uint) (*models.ChatbotUsageLog, error) {
	log, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("使用记录不存在")
	}
	return log, nil
}

func (s *UsageLogService) List(page, pageSize int, chatbotID, userID *uint, startDate, endDate *time.Time) ([]models.ChatbotUsageLog, int64, error) {
	logs, total, err := s.repo.List(page, pageSize, chatbotID, userID, startDate, endDate)
	if err != nil {
		return nil, 0, errors.New("获取使用记录列表失败")
	}
	return logs, total, nil
}

func (s *UsageLogService) GetChatbotUsageStats(chatbotID uint, startDate, endDate time.Time) (map[string]interface{}, error) {
	stats, err := s.repo.GetChatbotUsageStats(chatbotID, startDate, endDate)
	if err != nil {
		return nil, errors.New("获取机器人使用统计失败")
	}
	return stats, nil
}