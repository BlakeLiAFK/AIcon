package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// GeminiProvider Google Gemini 直连供应商
type GeminiProvider struct {
	APIKey string
	APIURL string
	Model  string
	Client *http.Client
}

func (g *GeminiProvider) Name() string { return "google" }

// gemini API 请求/响应结构
type geminiRequest struct {
	Contents         []geminiContent  `json:"contents"`
	GenerationConfig *geminiGenConfig `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string        `json:"text,omitempty"`
	InlineData *geminiInline `json:"inlineData,omitempty"`
}

type geminiInline struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiGenConfig struct {
	ResponseModalities []string         `json:"responseModalities,omitempty"`
	ImageConfig        *geminiImgConfig `json:"imageConfig,omitempty"`
}

type geminiImgConfig struct {
	AspectRatio string `json:"aspectRatio,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text       string `json:"text,omitempty"`
				InlineData *struct {
					MimeType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"inlineData,omitempty"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

func (g *GeminiProvider) GenerateImage(ctx context.Context, req GenerateRequest, onThinking func(string)) (*GenerateResult, error) {
	apiURL := g.APIURL
	if apiURL == "" {
		apiURL = "https://generativelanguage.googleapis.com"
	}
	model := g.Model
	if model == "" {
		model = "gemini-2.5-flash-image"
	}

	// 根据素材类型选择 prompt 构建方式
	var prompt string
	if req.AssetType == "" || req.AssetType == "icon" {
		prompt = BuildIconPrompt(req.Prompt)
	} else {
		prompt = BuildAssetPrompt(req.Prompt, req.AssetType, len(req.RefImages) > 0)
	}

	// 构建 parts（文本 + 可选参考图）
	parts := []geminiPart{{Text: prompt}}
	for _, refImg := range req.RefImages {
		parts = append(parts, geminiPart{
			InlineData: &geminiInline{
				MimeType: "image/png",
				Data:     base64.StdEncoding.EncodeToString(refImg),
			},
		})
	}

	// 确定宽高比，默认 1:1
	aspectRatio := req.AspectRatio
	if aspectRatio == "" {
		aspectRatio = "1:1"
	}

	body := geminiRequest{
		Contents: []geminiContent{
			{Parts: parts},
		},
		GenerationConfig: &geminiGenConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
			ImageConfig: &geminiImgConfig{
				AspectRatio: aspectRatio,
			},
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// 使用流式端点
	url := fmt.Sprintf("%s/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s",
		apiURL, model, g.APIKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	// 非 200 状态码: 读取全部错误信息
	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	// 解析 SSE 流
	var thinkingParts []string
	var imageData []byte
	var mimeType string

	scanner := bufio.NewScanner(resp.Body)
	// 图片数据可能很大，扩大 buffer
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "" {
			continue
		}

		var chunk geminiResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}

		if chunk.Error != nil {
			return nil, fmt.Errorf("API error: %s (code %d)", chunk.Error.Message, chunk.Error.Code)
		}

		for _, cand := range chunk.Candidates {
			for _, part := range cand.Content.Parts {
				if part.Text != "" {
					thinkingParts = append(thinkingParts, part.Text)
					if onThinking != nil {
						onThinking(part.Text)
					}
				}
				if part.InlineData != nil && part.InlineData.Data != "" {
					imgBytes, err := base64.StdEncoding.DecodeString(part.InlineData.Data)
					if err != nil {
						return nil, fmt.Errorf("decode image: %w", err)
					}
					imageData = imgBytes
					mimeType = part.InlineData.MimeType
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stream: %w", err)
	}

	if imageData == nil {
		return nil, fmt.Errorf("no image data in response")
	}

	return &GenerateResult{
		ImageData:    imageData,
		MimeType:     mimeType,
		ThinkingText: strings.Join(thinkingParts, ""),
	}, nil
}
