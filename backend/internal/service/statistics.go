package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
	"time"
)

type StatisticsService struct {
	repo *repository.StatisticsRepository
}

func NewStatisticsService(repo *repository.StatisticsRepository) *StatisticsService {
	return &StatisticsService{repo: repo}
}

func (s *StatisticsService) GetByDateRange(userID, chatbotID *uint, startDate, endDate time.Time) ([]models.ChatStatistics, error) {
	stats, err := s.repo.GetByDateRange(userID, chatbotID, startDate, endDate)
	if err != nil {
		return nil, errors.New("获取统计数据失败")
	}
	return stats, nil
}

func (s *StatisticsService) GetMonthlyStats(year, month int, userID, chatbotID *uint) ([]models.ChatStatistics, error) {
	stats, err := s.repo.GetMonthlyStats(year, month, userID, chatbotID)
	if err != nil {
		return nil, errors.New("获取月度统计数据失败")
	}
	return stats, nil
}

func (s *StatisticsService) GetTopUsersByMessages(limit int, startDate, endDate time.Time) ([]models.User, int64, error) {
	users, total, err := s.repo.GetTopUsersByMessages(limit, startDate, endDate)
	if err != nil {
		return nil, 0, errors.New("获取热门用户统计失败")
	}
	return users, total, nil
}

func (s *StatisticsService) GetTopChatbotsByUsage(limit int, startDate, endDate time.Time) ([]models.Chatbot, int64, error) {
	chatbots, total, err := s.repo.GetTopChatbotsByUsage(limit, startDate, endDate)
	if err != nil {
		return nil, 0, errors.New("获取热门机器人统计失败")
	}
	return chatbots, total, nil
}