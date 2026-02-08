package service

import (
	"fmt"
	"time"

	"aicon/internal/config"
	"aicon/internal/proxy"
)

// ConfigService 配置管理服务
type ConfigService struct{}

// GetAll 获取全部配置
func (s *ConfigService) GetAll() map[string]string {
	return config.GetAll()
}

// Get 获取单个配置
func (s *ConfigService) Get(key string) string {
	return config.Get(key)
}

// Set 设置配置
func (s *ConfigService) Set(key, value string) error {
	return config.Set(key, value)
}

// SaveAll 批量保存配置
func (s *ConfigService) SaveAll(items map[string]string) error {
	return config.SetBatch(items)
}

// TestProxy 测试代理连通性，返回延迟(ms)或错误
func (s *ConfigService) TestProxy(proxyType, proxyAddr, testURL string) (int64, error) {
	if testURL == "" {
		testURL = "https://www.google.com"
	}
	client := proxy.NewHTTPClient(proxyType, proxyAddr)
	client.Timeout = 10 * time.Second

	start := time.Now()
	resp, err := client.Get(testURL)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return 0, fmt.Errorf("connect failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return latency, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return latency, nil
}
