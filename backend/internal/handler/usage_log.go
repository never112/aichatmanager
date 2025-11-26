package handler

import (
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type UsageLogHandler struct {
	usageLogService *service.UsageLogService
}

func NewUsageLogHandler(usageLogService *service.UsageLogService) *UsageLogHandler {
	return &UsageLogHandler{usageLogService: usageLogService}
}

// GetUsageLogByID 根据ID获取使用记录
func (h *UsageLogHandler) GetUsageLogByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的使用记录ID")
		return
	}

	log, err := h.usageLogService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, log)
}

// ListUsageLogs 获取使用记录列表
func (h *UsageLogHandler) ListUsageLogs(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	chatbotIDStr := c.Query("chatbot_id")
	userIDStr := c.Query("user_id")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var chatbotID, userID *uint
	if chatbotIDStr != "" {
		if cid, err := strconv.ParseUint(chatbotIDStr, 10, 32); err == nil {
			cidVal := uint(cid)
			chatbotID = &cidVal
		}
	}
	if userIDStr != "" {
		if uid, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
			uidVal := uint(uid)
			userID = &uidVal
		}
	}

	var startDate, endDate *time.Time
	if startDateStr != "" {
		if sd, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = &sd
		}
	}
	if endDateStr != "" {
		if ed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = &ed
		}
	}

	logs, total, err := h.usageLogService.List(page, pageSize, chatbotID, userID, startDate, endDate)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, logs, total, page, pageSize)
}

// GetChatbotUsageStats 获取机器人使用统计
func (h *UsageLogHandler) GetChatbotUsageStats(c *gin.Context) {
	idStr := c.Param("id")
	chatbotID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(c, "无效的机器人ID")
		return
	}

	startDateStr := c.DefaultQuery("start_date", "")
	endDateStr := c.DefaultQuery("end_date", "")

	startDate := time.Now().AddDate(0, -1, 0) // 默认最近一个月
	endDate := time.Now()

	if startDateStr != "" {
		if sd, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = sd
		}
	}
	if endDateStr != "" {
		if ed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = ed
		}
	}

	stats, err := h.usageLogService.GetChatbotUsageStats(uint(chatbotID), startDate, endDate)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, stats)
}