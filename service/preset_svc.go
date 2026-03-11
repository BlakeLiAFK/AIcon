package service

import (
	"aicon/internal/database"
	"aicon/internal/preset"
)

// PresetService 预设管理服务
type PresetService struct{}

// GetAll 获取所有预设
func (s *PresetService) GetAll() ([]database.Preset, error) {
	return preset.GetAll()
}

// GetByCategory 按分类获取
func (s *PresetService) GetByCategory(category string) ([]database.Preset, error) {
	return preset.GetByCategory(category)
}

// GetCategories 获取分类列表
func (s *PresetService) GetCategories() []preset.Category {
	return preset.GetCategories()
}

// GetGlobalParams 获取全局参数定义 JSON
func (s *PresetService) GetGlobalParams() string {
	return preset.GetGlobalParams()
}

// GetAssetPresets 按素材类型获取预设（banner/screenshot）
func (s *PresetService) GetAssetPresets(assetType string) ([]database.Preset, error) {
	return preset.GetByAssetType(assetType)
}

// GetAssetCategories 按素材类型获取分类列表
func (s *PresetService) GetAssetCategories(assetType string) []preset.Category {
	return preset.GetCategoriesByAssetType(assetType)
}
