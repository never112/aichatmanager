package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
)

type ChatbotService struct {
	repo *repository.ChatbotRepository
}

func NewChatbotService(repo *repository.ChatbotRepository) *ChatbotService {
	return &ChatbotService{repo: repo}
}

type ChatbotCreateRequest struct {
	Name         string  `json:"name" binding:"required,max=100"`
	Description  string  `json:"description"`
	Avatar       string  `json:"avatar"`
	Model        string  `json:"model"`
	APIKey       string  `json:"api_key"`
	APIURL       string  `json:"api_url"`
	SystemPrompt string  `json:"system_prompt"`
	Temperature  float64 `json:"temperature" binding:"min=0,max=2"`
	MaxTokens    int     `json:"max_tokens" binding:"min=1,max=8000"`
}

type ChatbotUpdateRequest struct {
	Name         string  `json:"name" binding:"required,max=100"`
	Description  string  `json:"description"`
	Avatar       string  `json:"avatar"`
	Model        string  `json:"model"`
	APIKey       string  `json:"api_key"`
	APIURL       string  `json:"api_url"`
	SystemPrompt string  `json:"system_prompt"`
	Temperature  float64 `json:"temperature" binding:"min=0,max=2"`
	MaxTokens    int     `json:"max_tokens" binding:"min=1,max=8000"`
	Status       string  `json:"status" binding:"oneof=active inactive"`
}

func (s *ChatbotService) Create(req *ChatbotCreateRequest, createdBy uint) (*models.Chatbot, error) {
	// 检查机器人名称是否已存在
	exists, err := s.repo.ExistsByName(req.Name, nil)
	if err != nil {
		return nil, errors.New("检查机器人名称失败")
	}
	if exists {
		return nil, errors.New("机器人名称已存在")
	}

    chatbot := &models.Chatbot{
		Name:         req.Name,
		Description:  req.Description,
		Avatar:       req.Avatar,
		Model:        req.Model,
		APIKey:       req.APIKey,
		APIURL:       req.APIURL,
		SystemPrompt: req.SystemPrompt,
		Temperature:  req.Temperature,
		MaxTokens:    req.MaxTokens,
		Status:       "active",
        CreatedBy:    int64(createdBy),
    }

	err = s.repo.Create(chatbot)
	if err != nil {
		return nil, errors.New("创建机器人失败")
	}

	// 加载关联数据
    return s.repo.GetByID(uint(chatbot.ID))
}

func (s *ChatbotService) GetByID(id uint) (*models.Chatbot, error) {
	chatbot, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("机器人不存在")
	}
	return chatbot, nil
}

func (s *ChatbotService) Update(id uint, req *ChatbotUpdateRequest) error {
	chatbot, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("机器人不存在")
	}

	// 检查机器人名称是否被其他机器人使用
	exists, err := s.repo.ExistsByName(req.Name, &id)
	if err != nil {
		return errors.New("检查机器人名称失败")
	}
	if exists {
		return errors.New("机器人名称已被其他机器人使用")
	}

	chatbot.Name = req.Name
	chatbot.Description = req.Description
	chatbot.Avatar = req.Avatar
	chatbot.Model = req.Model
	chatbot.APIKey = req.APIKey
	chatbot.APIURL = req.APIURL
	chatbot.SystemPrompt = req.SystemPrompt
	chatbot.Temperature = req.Temperature
	chatbot.MaxTokens = req.MaxTokens
	chatbot.Status = req.Status

	return s.repo.Update(chatbot)
}

func (s *ChatbotService) Delete(id uint) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("机器人不存在")
	}

	return s.repo.Delete(id)
}

func (s *ChatbotService) List(page, pageSize int, userID *uint) ([]models.Chatbot, int64, error) {
	chatbots, total, err := s.repo.List(page, pageSize, userID)
	if err != nil {
		return nil, 0, errors.New("获取机器人列表失败")
	}
	return chatbots, total, nil
}

func (s *ChatbotService) GetActiveChatbots() ([]models.Chatbot, error) {
	chatbots, err := s.repo.GetActiveChatbots()
	if err != nil {
		return nil, errors.New("获取活跃机器人列表失败")
	}
	return chatbots, nil
}