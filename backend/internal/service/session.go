package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
	"fmt"
)

type SessionService struct {
	sessionRepo  *repository.SessionRepository
	messageRepo  *repository.MessageRepository
}

func NewSessionService(sessionRepo *repository.SessionRepository, messageRepo *repository.MessageRepository) *SessionService {
	return &SessionService{
		sessionRepo: sessionRepo,
		messageRepo: messageRepo,
	}
}

type SessionCreateRequest struct {
    Title     string `json:"title" binding:"required,max=200"`
    UserID    uint   `json:"user_id" binding:"required"`
    ChatbotID uint   `json:"chatbot_id" binding:"required"`
}

type SessionUpdateRequest struct {
	Title  string `json:"title" binding:"required,max=200"`
	Status string `json:"status" binding:"oneof=active archived deleted"`
}

func (s *SessionService) Create(req *SessionCreateRequest) (*models.ChatSession, error) {
    session := &models.ChatSession{
        Title:     req.Title,
        UserID:    int64(req.UserID),
        ChatbotID: int64(req.ChatbotID),
        Status:    "active",
    }

	err := s.sessionRepo.Create(session)
	if err != nil {
		return nil, errors.New("创建会话失败")
	}

    return s.sessionRepo.GetByID(uint(session.ID))
}

func (s *SessionService) GetByID(id uint) (*models.ChatSession, error) {
	session, err := s.sessionRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("会话不存在")
	}
	return session, nil
}

func (s *SessionService) Update(id uint, req *SessionUpdateRequest) error {
	session, err := s.sessionRepo.GetByID(id)
	if err != nil {
		return errors.New("会话不存在")
	}

	session.Title = req.Title
	session.Status = req.Status

	return s.sessionRepo.Update(session)
}

func (s *SessionService) Delete(id uint) error {
	_, err := s.sessionRepo.GetByID(id)
	if err != nil {
		return errors.New("会话不存在")
	}

	return s.sessionRepo.Delete(id)
}

func (s *SessionService) List(page, pageSize int, userID, chatbotID *uint) ([]models.ChatSession, int64, error) {
	sessions, total, err := s.sessionRepo.List(page, pageSize, userID, chatbotID)
	if err != nil {
		return nil, 0, errors.New("获取会话列表失败")
	}
	return sessions, total, nil
}

func (s *SessionService) GetUserSessions(userID uint, page, pageSize int) ([]models.ChatSession, int64, error) {
	sessions, total, err := s.sessionRepo.GetUserSessions(userID, page, pageSize)
	if err != nil {
		return nil, 0, errors.New("获取用户会话列表失败")
	}
	return sessions, total, nil
}

func (s *SessionService) GetSessionWithMessages(sessionID uint, page, pageSize int) (*models.ChatSession, []models.ChatMessage, int64, error) {
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, nil, 0, errors.New("会话不存在")
	}

	messages, total, err := s.messageRepo.GetSessionMessages(sessionID, page, pageSize)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("获取消息列表失败: %v", err)
	}

	return session, messages, total, nil
}