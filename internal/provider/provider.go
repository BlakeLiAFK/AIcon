package provider

import (
	"context"
	"fmt"
)

// GenerateRequest 生成请求
type GenerateRequest struct {
	Prompt      string   `json:"prompt"`
	RefImages   [][]byte `json:"refImages,omitempty"`   // 参考图原始数据（可选）
	AspectRatio string   `json:"aspectRatio,omitempty"` // 宽高比：1:1 3:4 4:3 9:16 16:9
	AssetType   string   `json:"assetType,omitempty"`   // 素材类型：icon banner screenshot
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

// BuildAssetPrompt 构造应用商店素材 prompt
// assetType: "banner" | "screenshot"
// hasRefImage: 是否有参考图
func BuildAssetPrompt(userPrompt string, assetType string, hasRefImage bool) string {
	switch assetType {
	case "screenshot":
		if hasRefImage {
			return fmt.Sprintf(
				"Using the provided image as the app screenshot content, create a professional app store "+
					"marketing graphic. Place the screenshot content clearly visible within the design. "+
					"Add a stylish background, decorative elements, and optionally a subtle device frame. "+
					"Make it visually compelling and suitable for app store submission. "+
					"STRICT RULE: Keep the app interface content readable. No additional text overlays. "+
					"Style specification: %s",
				userPrompt,
			)
		}
		return fmt.Sprintf(
			"Create a professional app store screenshot mockup in portrait orientation. "+
				"Design a polished marketing graphic that looks like a real app screen with engaging visual style. "+
				"Include clean UI elements, appealing background, and compelling composition. "+
				"Suitable for app store submission. No watermarks. "+
				"Style specification: %s",
			userPrompt,
		)
	default: // "banner", "feature"
		return fmt.Sprintf(
			"Create a wide-format marketing banner graphic in landscape/widescreen orientation. "+
				"Abstract composition with professional visual design. "+
				"STRICT RULE: No text, no letters, no words, no UI mockups, no phone frames, no human faces. "+
				"Pure visual and abstract graphic elements only. "+
				"Professional SaaS / tech product aesthetic. "+
				"Design specification: %s",
			userPrompt,
		)
	}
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
