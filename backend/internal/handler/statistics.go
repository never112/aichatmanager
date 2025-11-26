package handler

import (
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type StatisticsHandler struct {
	statisticsService *service.StatisticsService
}

func NewStatisticsHandler(statisticsService *service.StatisticsService) *StatisticsHandler {
	return &StatisticsHandler{statisticsService: statisticsService}
}

// GetStatisticsByDateRange 根据日期范围获取统计数据
func (h *StatisticsHandler) GetStatisticsByDateRange(c *gin.Context) {
	userIDStr := c.Query("user_id")
	chatbotIDStr := c.Query("chatbot_id")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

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

	stats, err := h.statisticsService.GetByDateRange(userID, chatbotID, startDate, endDate)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, stats)
}

// GetMonthlyStats 获取月度统计数据
func (h *StatisticsHandler) GetMonthlyStats(c *gin.Context) {
	userIDStr := c.Query("user_id")
	chatbotIDStr := c.Query("chatbot_id")
	yearStr := c.Param("year")
	monthStr := c.Param("month")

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

	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 || year > 2100 {
		utils.BadRequest(c, "无效的年份")
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		utils.BadRequest(c, "无效的月份")
		return
	}

	stats, err := h.statisticsService.GetMonthlyStats(year, month, userID, chatbotID)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, stats)
}

// GetTopUsersByMessages 获取热门用户统计
func (h *StatisticsHandler) GetTopUsersByMessages(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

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

	users, total, err := h.statisticsService.GetTopUsersByMessages(limit, startDate, endDate)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, users, total, 1, limit)
}

// GetTopChatbotsByUsage 获取热门机器人统计
func (h *StatisticsHandler) GetTopChatbotsByUsage(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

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

	chatbots, total, err := h.statisticsService.GetTopChatbotsByUsage(limit, startDate, endDate)
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.PageSuccess(c, chatbots, total, 1, limit)
}