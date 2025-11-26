package repository

import (
	"aichatmgnt/internal/models"
	"gorm.io/gorm"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Create(message *models.ChatMessage) error {
	return r.db.Create(message).Error
}

func (r *MessageRepository) GetByID(id uint) (*models.ChatMessage, error) {
	var message models.ChatMessage
	err := r.db.Preload("Session").Preload("User").Preload("Chatbot").First(&message, id).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *MessageRepository) Update(message *models.ChatMessage) error {
	return r.db.Save(message).Error
}

func (r *MessageRepository) Delete(id uint) error {
	return r.db.Delete(&models.ChatMessage{}, id).Error
}

func (r *MessageRepository) GetSessionMessages(sessionID uint, page, pageSize int) ([]models.ChatMessage, int64, error) {
	var messages []models.ChatMessage
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.ChatMessage{}).Where("session_id = ?", sessionID).Preload("User").Preload("Chatbot")

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at ASC").Offset(offset).Limit(pageSize).Find(&messages).Error
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

func (r *MessageRepository) MarkAsRead(messageID uint) error {
	return r.db.Model(&models.ChatMessage{}).Where("id = ?", messageID).Update("is_read", true).Error
}

func (r *MessageRepository) MarkSessionAsRead(sessionID uint) error {
	return r.db.Model(&models.ChatMessage{}).Where("session_id = ? AND message_type = ?", sessionID, "bot").Update("is_read", true).Error
}

func (r *MessageRepository) GetUserUnreadCount(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.ChatMessage{}).Where("user_id = ? AND message_type = ? AND is_read = ?", userID, "bot", false).Count(&count).Error
	return count, err
}

func (r *MessageRepository) List(page, pageSize int, userID, chatbotID, sessionID *uint) ([]models.ChatMessage, int64, error) {
	var messages []models.ChatMessage
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.ChatMessage{}).Preload("Session").Preload("User").Preload("Chatbot")

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if chatbotID != nil {
		query = query.Where("chatbot_id = ?", *chatbotID)
	}
	if sessionID != nil {
		query = query.Where("session_id = ?", *sessionID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&messages).Error
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}