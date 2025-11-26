package handler

import (
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ChatbotHandler struct {
	chatbotService *service.ChatbotService
}

func NewChatbotHandler(chatbotService *service.ChatbotService) *ChatbotHandler {
	return &ChatbotHandler{chatbotService: chatbotService}
}

// CreateChatbot 创建聊天机器人
func (h *ChatbotHandler) CreateChatbot(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	var req service.ChatbotCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	chatbot, err := h.chatbotService.Create(&req, userID.(uint))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", chatbot)
}

// GetChatbotByID 根据ID获取聊天机器人
func (h *ChatbotHandler) GetChatbotByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的机器人ID")
		return
	}

	chatbot, err := h.chatbotService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, chatbot)
}

// UpdateChatbot 更新聊天机器人
func (h *ChatbotHandler) UpdateChatbot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的机器人ID")
		return
	}

	var req service.ChatbotUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	err = h.chatbotService.Update(uint(id), &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteChatbot 删除聊天机器人
func (h *ChatbotHandler) DeleteChatbot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的机器人ID")
		return
	}

	err = h.chatbotService.Delete(uint(id))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// ListChatbots 获取聊天机器人列表
func (h *ChatbotHandler) ListChatbots(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	userIDStr := c.Query("user_id")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var userID *uint
	if userIDStr != "" {
		if uid, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
			uidVal := uint(uid)
			userID = &uidVal
		}
	}

	chatbots, total, err := h.chatbotService.List(page, pageSize, userID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, chatbots, total, page, pageSize)
}

// GetActiveChatbots 获取活跃的聊天机器人列表
func (h *ChatbotHandler) GetActiveChatbots(c *gin.Context) {
	chatbots, err := h.chatbotService.GetActiveChatbots()
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, chatbots)
}