package handler

import (
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	sessionService *service.SessionService
}

func NewSessionHandler(sessionService *service.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

// CreateSession 创建聊天会话
func (h *SessionHandler) CreateSession(c *gin.Context) {
	var req service.SessionCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	session, err := h.sessionService.Create(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "创建成功", session)
}

// GetSessionByID 根据ID获取聊天会话
func (h *SessionHandler) GetSessionByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的会话ID")
		return
	}

	session, err := h.sessionService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, session)
}

// GetSessionWithMessages 获取会话及其消息
func (h *SessionHandler) GetSessionWithMessages(c *gin.Context) {
	idStr := c.Param("id")
	sessionID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的会话ID")
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	session, messages, total, err := h.sessionService.GetSessionWithMessages(uint(sessionID), page, pageSize)
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	result := map[string]interface{}{
		"session":  session,
		"messages": messages,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}

	utils.Success(c, result)
}

// UpdateSession 更新聊天会话
func (h *SessionHandler) UpdateSession(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的会话ID")
		return
	}

	var req service.SessionUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	err = h.sessionService.Update(uint(id), &req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteSession 删除聊天会话
func (h *SessionHandler) DeleteSession(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的会话ID")
		return
	}

	err = h.sessionService.Delete(uint(id))
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "删除成功", nil)
}

// ListSessions 获取聊天会话列表
func (h *SessionHandler) ListSessions(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	userIDStr := c.Query("user_id")
	chatbotIDStr := c.Query("chatbot_id")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var userID, chatbotID *uint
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

	sessions, total, err := h.sessionService.List(page, pageSize, userID, chatbotID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, sessions, total, page, pageSize)
}

// GetUserSessions 获取用户的聊天会话列表
func (h *SessionHandler) GetUserSessions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "用户未登录")
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	sessions, total, err := h.sessionService.GetUserSessions(userID.(uint), page, pageSize)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, sessions, total, page, pageSize)
}