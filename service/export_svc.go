package service

import (
	"os"
	"path/filepath"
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
