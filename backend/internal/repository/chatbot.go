package repository

import (
	"aichatmgnt/internal/models"
	"gorm.io/gorm"
)

type ChatbotRepository struct {
	db *gorm.DB
}

func NewChatbotRepository(db *gorm.DB) *ChatbotRepository {
	return &ChatbotRepository{db: db}
}

func (r *ChatbotRepository) Create(chatbot *models.Chatbot) error {
	return r.db.Create(chatbot).Error
}

func (r *ChatbotRepository) GetByID(id uint) (*models.Chatbot, error) {
	var chatbot models.Chatbot
	err := r.db.Preload("Creator").First(&chatbot, id).Error
	if err != nil {
		return nil, err
	}
	return &chatbot, nil
}

func (r *ChatbotRepository) Update(chatbot *models.Chatbot) error {
	return r.db.Save(chatbot).Error
}

func (r *ChatbotRepository) Delete(id uint) error {
	return r.db.Delete(&models.Chatbot{}, id).Error
}

func (r *ChatbotRepository) List(page, pageSize int, userID *uint) ([]models.Chatbot, int64, error) {
	var chatbots []models.Chatbot
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.Model(&models.Chatbot{}).Preload("Creator")

	if userID != nil {
		query = query.Where("created_by = ?", *userID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset(offset).Limit(pageSize).Find(&chatbots).Error
	if err != nil {
		return nil, 0, err
	}

	return chatbots, total, nil
}

func (r *ChatbotRepository) GetActiveChatbots() ([]models.Chatbot, error) {
	var chatbots []models.Chatbot
	err := r.db.Where("status = ?", "active").Find(&chatbots).Error
	return chatbots, err
}

func (r *ChatbotRepository) ExistsByName(name string, excludeID *uint) (bool, error) {
	var count int64
	query := r.db.Model(&models.Chatbot{}).Where("name = ?", name)
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}