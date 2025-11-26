package handler

import (
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	messageService *service.MessageService
}

func NewMessageHandler(messageService *service.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

// CreateMessage 创建消息
func (h *MessageHandler) CreateMessage(c *gin.Context) {
	var req service.MessageCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	message, err := h.messageService.Create(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", message)
}

// GetMessageByID 根据ID获取消息
func (h *MessageHandler) GetMessageByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的消息ID")
		return
	}

	message, err := h.messageService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, message)
}

// MarkMessageAsRead 标记消息为已读
func (h *MessageHandler) MarkMessageAsRead(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的消息ID")
		return
	}

	err = h.messageService.MarkAsRead(uint(id))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "标记已读成功", nil)
}

// MarkSessionAsRead 标记会话的所有机器人消息为已读
func (h *MessageHandler) MarkSessionAsRead(c *gin.Context) {
	idStr := c.Param("id")
	sessionID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的会话ID")
		return
	}

	err = h.messageService.MarkSessionAsRead(uint(sessionID))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "标记会话消息已读成功", nil)
}

// GetUserUnreadCount 获取用户未读消息数量
func (h *MessageHandler) GetUserUnreadCount(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	count, err := h.messageService.GetUserUnreadCount(userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, map[string]interface{}{
		"unread_count": count,
	})
}

// ListMessages 获取消息列表
func (h *MessageHandler) ListMessages(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	userIDStr := c.Query("user_id")
	chatbotIDStr := c.Query("chatbot_id")
	sessionIDStr := c.Query("session_id")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var userID, chatbotID, sessionID *uint
	if userIDStr != "" {
		if uid, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
			uidVal := uint(uid)
			userID = &uidVal
		}
	}
	if chatbotIDStr != "" {
		if cid, err := strconv.ParseUint(chatbotIDStr, 10, 32); err == nil {
			cidVal := uint(cid)
			chatbotID = &cidVal
		}
	}
	if sessionIDStr != "" {
		if sid, err := strconv.ParseUint(sessionIDStr, 10, 32); err == nil {
			sidVal := uint(sid)
			sessionID = &sidVal
		}
	}

	messages, total, err := h.messageService.List(page, pageSize, userID, chatbotID, sessionID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, messages, total, page, pageSize)
}