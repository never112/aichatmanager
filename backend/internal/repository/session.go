package repository

import (
	"aichatmgnt/internal/models"
	"gorm.io/gorm"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(session *models.ChatSession) error {
	return r.db.Create(session).Error
}

func (r *SessionRepository) GetByID(id uint) (*models.ChatSession, error) {
	var session models.ChatSession
	err := r.db.Preload("User").Preload("Chatbot").First(&session, id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) Update(session *models.ChatSession) error {
	return r.db.Save(session).Error
}

func (r *SessionRepository) Delete(id uint) error {
	return r.db.Delete(&models.ChatSession{}, id).Error
}

func (r *SessionRepository) List(page, pageSize int, userID, chatbotID *uint) ([]models.ChatSession, int64, error) {
	var sessions []models.ChatSession
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.ChatSession{}).Preload("User").Preload("Chatbot")

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if chatbotID != nil {
		query = query.Where("chatbot_id = ?", *chatbotID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("updated_at DESC").Offset(offset).Limit(pageSize).Find(&sessions).Error
	if err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

func (r *SessionRepository) GetUserSessions(userID uint, page, pageSize int) ([]models.ChatSession, int64, error) {
	var sessions []models.ChatSession
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.ChatSession{}).Preload("Chatbot").Where("user_id = ? AND status = ?", userID, "active")

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("updated_at DESC").Offset(offset).Limit(pageSize).Find(&sessions).Error
	if err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}