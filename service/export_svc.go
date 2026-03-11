package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aicon/internal/exporter"
)

// ExportService 图标导出服务
type ExportService struct{}

// PlatformInfo 平台信息（返回给前端）
type PlatformInfo struct {
	Key    string `json:"key"`
	NameZh string `json:"nameZh"`
	NameEn string `json:"nameEn"`
	Count  int    `json:"count"`
}

// GetPlatforms 获取支持的导出平台列表
func (s *ExportService) GetPlatforms() []PlatformInfo {
	platforms := []PlatformInfo{
		{Key: "ios", NameZh: "iOS", NameEn: "iOS", Count: len(exporter.PlatformSizes["ios"])},
		{Key: "android", NameZh: "Android", NameEn: "Android", Count: len(exporter.PlatformSizes["android"])},
		{Key: "macos", NameZh: "macOS", NameEn: "macOS", Count: len(exporter.PlatformSizes["macos"])},
		{Key: "windows", NameZh: "Windows", NameEn: "Windows", Count: len(exporter.PlatformSizes["windows"])},
		{Key: "linux", NameZh: "Linux", NameEn: "Linux", Count: len(exporter.PlatformSizes["linux"])},
		{Key: "web", NameZh: "Web/PWA", NameEn: "Web/PWA", Count: len(exporter.PlatformSizes["web"])},
	}
	return platforms
}

// AssetSpecInfo 素材规格信息（返回给前端）
type AssetSpecInfo struct {
	Key       string `json:"key"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Platform  string `json:"platform"`
	AssetType string `json:"assetType"`
	NameZh    string `json:"nameZh"`
	NameEn    string `json:"nameEn"`
}

// GetAssetSpecs 获取应用商店素材规格列表（按顺序）
func (s *ExportService) GetAssetSpecs() []AssetSpecInfo {
	result := make([]AssetSpecInfo, 0, len(exporter.StoreAssetSpecOrder))
	for _, key := range exporter.StoreAssetSpecOrder {
		spec, ok := exporter.StoreAssetSpecs[key]
		if !ok {
			continue
		}
		result = append(result, AssetSpecInfo{
			Key:       key,
			Width:     spec.Width,
			Height:    spec.Height,
			Platform:  spec.Platform,
			AssetType: spec.AssetType,
			NameZh:    spec.NameZh,
			NameEn:    spec.NameEn,
		})
	}
	return result
}

// ExportAsset 导出单个应用商店素材为 PNG 文件
// targetSpec 可以是预定义 key（如 "google_play_feature"）或自定义格式 "custom_WxH"
func (s *ExportService) ExportAsset(historyID int64, targetSpec string, outputPath string) (*exporter.ExportResult, error) {
	// 展开 ~ 为用户主目录
	if strings.HasPrefix(outputPath, "~/") {
		home, _ := os.UserHomeDir()
		outputPath = filepath.Join(home, outputPath[2:])
	}

	// 解析规格：支持预定义 key 和 custom_WxH 两种格式
	var spec exporter.AssetSpec
	if strings.HasPrefix(targetSpec, "custom_") {
		parts := strings.SplitN(targetSpec[7:], "x", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid custom spec format: %s", targetSpec)
		}
		w, e1 := strconv.Atoi(parts[0])
		h, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil || w <= 0 || h <= 0 {
			return nil, fmt.Errorf("invalid custom spec dimensions: %s", targetSpec)
		}
		spec = exporter.AssetSpec{Width: w, Height: h, NameZh: "自定义", NameEn: "Custom"}
	} else {
		var ok bool
		spec, ok = exporter.StoreAssetSpecs[targetSpec]
		if !ok {
			return nil, fmt.Errorf("unknown asset spec: %s", targetSpec)
		}
	}

	// 获取图片数据
	genSvc := &GenerateService{}
	imgData, err := genSvc.GetImageData(historyID)
	if err != nil {
		return nil, err
	}

	return exporter.ExportAsset(exporter.AssetExportRequest{
		ImageData:  imgData,
		TargetSpec: spec,
		OutputPath: outputPath,
		SpecKey:    targetSpec,
	})
}

// Export 导出图标
func (s *ExportService) Export(historyID int64, platforms []string, outputPath string) (*exporter.ExportResult, error) {
	// 展开 ~ 为用户主目录
	if strings.HasPrefix(outputPath, "~/") {
		home, _ := os.UserHomeDir()
		outputPath = filepath.Join(home, outputPath[2:])
	}

	genSvc := &GenerateService{}
	imgData, err := genSvc.GetImageData(historyID)
	if err != nil {
		return nil, err
	}
	return exporter.Export(exporter.ExportRequest{
		ImageData:  imgData,
		Platforms:  platforms,
		OutputPath: outputPath,
	})
}
