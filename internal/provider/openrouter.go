package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// OpenRouterProvider OpenRouter 供应商
type OpenRouterProvider struct {
	APIKey string
	Model  string
	Client *http.Client
}

func (o *OpenRouterProvider) Name() string { return "openrouter" }

// OpenRouter 兼容 OpenAI 格式
type orRequest struct {
	Model      string      `json:"model"`
	Messages   []orMessage `json:"messages"`
	Modalities []string    `json:"modalities,omitempty"`
}

type orMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// orContentPart multimodal 内容项（文本或图片）
type orContentPart struct {
	Type     string      `json:"type"`
	Text     string      `json:"text,omitempty"`
	ImageURL *orImageURL `json:"image_url,omitempty"`
}

// orImageURL 图片 URL（支持 data URL）
type orImageURL struct {
	URL string `json:"url"`
}

// orMessageMulti multimodal 消息（content 为数组）
type orMessageMulti struct {
	Role    string          `json:"role"`
	Content []orContentPart `json:"content"`
}

// orRequestMulti multimodal 请求（支持参考图）
type orRequestMulti struct {
	Model      string           `json:"model"`
	Messages   []orMessageMulti `json:"messages"`
	Modalities []string         `json:"modalities,omitempty"`
}

type orResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
			Images  []struct {
				Type     string `json:"type"`
				ImageURL *struct {
					URL string `json:"url"`
				} `json:"image_url,omitempty"`
			} `json:"images,omitempty"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (o *OpenRouterProvider) GenerateImage(ctx context.Context, req GenerateRequest, onThinking func(string)) (*GenerateResult, error) {
	model := o.Model
	if model == "" {
		model = "google/gemini-2.5-flash-image"
	}

	// 根据素材类型选择 prompt 构建方式
	var prompt string
	if req.AssetType == "" || req.AssetType == "icon" {
		prompt = BuildIconPrompt(req.Prompt)
	} else {
		prompt = BuildAssetPrompt(req.Prompt, req.AssetType, len(req.RefImages) > 0)
	}

	var jsonData []byte
	var err error

	if len(req.RefImages) > 0 {
		// 有参考图：使用 multimodal 格式，content 为数组
		parts := []orContentPart{{Type: "text", Text: prompt}}
		for _, refImg := range req.RefImages {
			dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(refImg)
			parts = append(parts, orContentPart{
				Type:     "image_url",
				ImageURL: &orImageURL{URL: dataURL},
			})
		}
		multiReq := orRequestMulti{
			Model:      model,
			Messages:   []orMessageMulti{{Role: "user", Content: parts}},
			Modalities: []string{"image", "text"},
		}
		jsonData, err = json.Marshal(multiReq)
	} else {
		// 纯文本格式（原有逻辑）
		body := orRequest{
			Model:      model,
			Messages:   []orMessage{{Role: "user", Content: prompt}},
			Modalities: []string{"image", "text"},
		}
		jsonData, err = json.Marshal(body)
	}

	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+o.APIKey)

	resp, err := o.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var orResp orResponse
	if err := json.Unmarshal(respBody, &orResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if orResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", orResp.Error.Message)
	}

	// 提取推理文本
	var thinkingText string
	for _, choice := range orResp.Choices {
		if choice.Message.Content != "" {
			thinkingText = choice.Message.Content
			if onThinking != nil {
				onThinking(thinkingText)
			}
		}
	}

	// 图片通过 images[].image_url.url 返回 data URL
	for _, choice := range orResp.Choices {
		for _, img := range choice.Message.Images {
			if img.ImageURL == nil || img.ImageURL.URL == "" {
				continue
			}
			imgData, err := parseDataURL(img.ImageURL.URL)
			if err == nil {
				return &GenerateResult{
					ImageData:    imgData,
					MimeType:     "image/png",
					ThinkingText: thinkingText,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("no image data in response")
}

// parseDataURL 解析 data:image/png;base64,xxx 格式
func parseDataURL(dataURL string) ([]byte, error) {
	_, b64Data, ok := strings.Cut(dataURL, ",")
	if !ok {
		return nil, fmt.Errorf("invalid data URL")
	}
	return base64.StdEncoding.DecodeString(b64Data)
}
