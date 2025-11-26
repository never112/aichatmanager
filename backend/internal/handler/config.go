package handler

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/service"
	"aichatmgnt/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ConfigHandler struct {
	configService *service.ConfigService
}

func NewConfigHandler(configService *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{configService: configService}
}

// GetConfigByKey 根据键获取配置
func (h *ConfigHandler) GetConfigByKey(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		utils.BadRequest(c, "配置键不能为空")
		return
	}

	config, err := h.configService.GetByKey(key)
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}

	utils.Success(c, config)
}

// UpdateConfig 更新配置
func (h *ConfigHandler) UpdateConfig(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		utils.BadRequest(c, "配置键不能为空")
		return
	}

	var req models.SystemConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	req.ConfigKey = key
	err := h.configService.Update(&req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "更新成功", nil)
}

// ListConfigs 获取配置列表
func (h *ConfigHandler) ListConfigs(c *gin.Context) {
	configs, err := h.configService.List()
	if err != nil {
		utils.InternalServerError(c, err.Error())
		return
	}

	utils.Success(c, configs)
}

// UpsertConfig 更新或插入配置
func (h *ConfigHandler) UpsertConfig(c *gin.Context) {
	var req struct {
		Key         string `json:"key" binding:"required"`
		Value       string `json:"value" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	err := h.configService.Upsert(req.Key, req.Value, req.Description)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "保存成功", nil)
}