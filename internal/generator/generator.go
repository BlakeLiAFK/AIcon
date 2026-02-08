package generator

import (
	"context"
	"fmt"

	"aicon/internal/config"
	"aicon/internal/provider"
	"aicon/internal/proxy"
)

// Generate 根据当前配置生成图标
func Generate(ctx context.Context, prompt string, onThinking func(string)) (*provider.GenerateResult, error) {
	p, err := currentProvider()
	if err != nil {
		return nil, err
	}
	return p.GenerateImage(ctx, provider.GenerateRequest{Prompt: prompt}, onThinking)
}

// currentProvider 根据配置创建当前供应商实例
func currentProvider() (provider.Provider, error) {
	providerName := config.Get("provider")
	proxyType := config.Get("proxy_type")
	proxyAddr := config.Get("proxy_addr")
	client := proxy.NewHTTPClient(proxyType, proxyAddr)

	switch providerName {
	case "google":
		apiKey := config.Get("api_key")
		if apiKey == "" {
			return nil, fmt.Errorf("Google Gemini API Key is not configured")
		}
		return &provider.GeminiProvider{
			APIKey: apiKey,
			APIURL: config.Get("api_url"),
			Model:  config.Get("model"),
			Client: client,
		}, nil

	case "openrouter":
		apiKey := config.Get("openrouter_api_key")
		if apiKey == "" {
			return nil, fmt.Errorf("OpenRouter API Key is not configured")
		}
		return &provider.OpenRouterProvider{
			APIKey: apiKey,
			Model:  config.Get("openrouter_model"),
			Client: client,
		}, nil

	case "custom":
		return &provider.CustomProvider{
			APIKey: config.Get("custom_api_key"),
			APIURL: config.Get("custom_api_url"),
			Model:  config.Get("custom_model"),
			Client: client,
		}, nil

	default:
		return nil, fmt.Errorf("unknown provider: %s", providerName)
	}
}
