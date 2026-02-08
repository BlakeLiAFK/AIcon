package provider

import (
	"context"
	"fmt"
)

// GenerateRequest 生成请求
type GenerateRequest struct {
	Prompt string `json:"prompt"`
}

// GenerateResult 生成结果
type GenerateResult struct {
	ImageData    []byte `json:"imageData"`
	MimeType     string `json:"mimeType"`
	ThinkingText string `json:"thinkingText"`
}

// Provider AI 图像生成供应商接口
type Provider interface {
	Name() string
	GenerateImage(ctx context.Context, req GenerateRequest, onThinking func(string)) (*GenerateResult, error)
}

// BuildIconPrompt 构造图标生成 prompt，统一添加约束
func BuildIconPrompt(userPrompt string) string {
	return fmt.Sprintf(
		"Create a single square app icon at 1024x1024 resolution. "+
			"The icon should have smoothly rounded corners like iOS or macOS app icons. "+
			"Place the main subject centered in the frame with a clean, balanced composition. "+
			"Use rich, harmonious colors with professional lighting and subtle shadows to give the icon depth and dimension. "+
			"Keep the design simple with one clear focal point — avoid clutter or overly complex details. "+
			"STRICT RULE: The image must contain absolutely NO text, NO letters, NO numbers, NO words, NO characters, "+
			"NO writing, NO labels, NO watermarks, and NO symbols that look like text. "+
			"This is a purely visual icon — every element must be graphical, not typographic. "+
			"Design specification: %s",
		userPrompt,
	)
}
