package repository

import (
	"aichatmgnt/internal/models"
	"gorm.io/gorm"
)

type ConfigRepository struct {
	db *gorm.DB
}

func NewConfigRepository(db *gorm.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) Create(config *models.SystemConfig) error {
	return r.db.Create(config).Error
}

func (r *ConfigRepository) GetByKey(key string) (*models.SystemConfig, error) {
	var config models.SystemConfig
	err := r.db.Where("config_key = ?", key).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *ConfigRepository) Update(config *models.SystemConfig) error {
	return r.db.Save(config).Error
}

func (r *ConfigRepository) List() ([]models.SystemConfig, error) {
	var configs []models.SystemConfig
	err := r.db.Find(&configs).Error
	return configs, err
}

func (r *ConfigRepository) Upsert(key, value, description string) error {
	config := models.SystemConfig{
		ConfigKey:   key,
		ConfigValue: value,
		Description: description,
	}
	return r.db.Where("config_key = ?", key).Assign(config).FirstOrCreate(&config).Error
}

func (r *ConfigRepository) Delete(key string) error {
	return r.db.Where("config_key = ?", key).Delete(&models.SystemConfig{}).Error
}