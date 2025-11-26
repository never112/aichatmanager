package service

import (
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"errors"
)

type ConfigService struct {
	repo *repository.ConfigRepository
}

func NewConfigService(repo *repository.ConfigRepository) *ConfigService {
	return &ConfigService{repo: repo}
}

func (s *ConfigService) GetByKey(key string) (*models.SystemConfig, error) {
	config, err := s.repo.GetByKey(key)
	if err != nil {
		return nil, errors.New("配置不存在")
	}
	return config, nil
}

func (s *ConfigService) Update(config *models.SystemConfig) error {
	err := s.repo.Update(config)
	if err != nil {
		return errors.New("更新配置失败")
	}
	return nil
}

func (s *ConfigService) List() ([]models.SystemConfig, error) {
	configs, err := s.repo.List()
	if err != nil {
		return nil, errors.New("获取配置列表失败")
	}
	return configs, nil
}

func (s *ConfigService) Upsert(key, value, description string) error {
	err := s.repo.Upsert(key, value, description)
	if err != nil {
		return errors.New("更新配置失败")
	}
	return nil
}