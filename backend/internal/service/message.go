package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
)

type MessageService struct {
	repo *repository.MessageRepository
}

func NewMessageService(repo *repository.MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

type MessageCreateRequest struct {
    SessionID   uint   `json:"session_id" binding:"required"`
    UserID      uint   `json:"user_id" binding:"required"`
    ChatbotID   uint   `json:"chatbot_id" binding:"required"`
    MessageType string `json:"message_type" binding:"required,oneof=user bot"`
    Content     string `json:"content" binding:"required"`
    TokensUsed  int    `json:"tokens_used"`
}

func (s *MessageService) Create(req *MessageCreateRequest) (*models.ChatMessage, error) {
    message := &models.ChatMessage{
        SessionID:   int64(req.SessionID),
        UserID:      int64(req.UserID),
        ChatbotID:   int64(req.ChatbotID),
        MessageType: req.MessageType,
        Content:     req.Content,
        TokensUsed:  req.TokensUsed,
        IsRead:      req.MessageType == "user", // 用户消息默认已读，机器人消息默认未读
    }

	err := s.repo.Create(message)
	if err != nil {
		return nil, errors.New("创建消息失败")
	}

    return s.repo.GetByID(uint(message.ID))
}

func (s *MessageService) GetByID(id uint) (*models.ChatMessage, error) {
	message, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("消息不存在")
	}
	return message, nil
}

func (s *MessageService) MarkAsRead(messageID uint) error {
	err := s.repo.MarkAsRead(messageID)
	if err != nil {
		return errors.New("标记已读失败")
	}
	return nil
}

func (s *MessageService) MarkSessionAsRead(sessionID uint) error {
	err := s.repo.MarkSessionAsRead(sessionID)
	if err != nil {
		return errors.New("标记会话消息已读失败")
	}
	return nil
}

func (s *MessageService) GetUserUnreadCount(userID uint) (int64, error) {
	count, err := s.repo.GetUserUnreadCount(userID)
	if err != nil {
		return 0, errors.New("获取未读消息数量失败")
	}
	return count, nil
}

func (s *MessageService) List(page, pageSize int, userID, chatbotID, sessionID *uint) ([]models.ChatMessage, int64, error) {
	messages, total, err := s.repo.List(page, pageSize, userID, chatbotID, sessionID)
	if err != nil {
		return nil, 0, errors.New("获取消息列表失败")
	}
	return messages, total, nil
}