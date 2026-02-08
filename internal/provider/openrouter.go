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

	iconPrompt := BuildIconPrompt(req.Prompt)

	body := orRequest{
		Model: model,
		Messages: []orMessage{
			{Role: "user", Content: iconPrompt},
		},
		Modalities: []string{"image", "text"},
	}

	jsonData, err := json.Marshal(body)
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
	idx := strings.Index(dataURL, ",")
	if idx < 0 {
		return nil, fmt.Errorf("invalid data URL")
	}
	b64Data := dataURL[idx+1:]
	return base64.StdEncoding.DecodeString(b64Data)
}
