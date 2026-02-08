package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CustomProvider 自定义 OpenAI 兼容供应商
type CustomProvider struct {
	APIKey string
	APIURL string
	Model  string
	Client *http.Client
}

func (c *CustomProvider) Name() string { return "custom" }

func (c *CustomProvider) GenerateImage(ctx context.Context, req GenerateRequest, onThinking func(string)) (*GenerateResult, error) {
	if c.APIURL == "" || c.Model == "" {
		return nil, fmt.Errorf("custom provider requires api_url and model")
	}

	iconPrompt := BuildIconPrompt(req.Prompt)

	body := orRequest{
		Model: c.Model,
		Messages: []orMessage{
			{Role: "user", Content: iconPrompt},
		},
		Modalities: []string{"image", "text"},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	apiURL := c.APIURL
	if apiURL[len(apiURL)-1] != '/' {
		apiURL += "/"
	}
	apiURL += "v1/chat/completions"

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.Client.Do(httpReq)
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
