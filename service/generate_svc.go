package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"aicon/internal/config"
	"aicon/internal/database"
	"aicon/internal/exporter"
	"aicon/internal/generator"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/image/draw"
)

// GenerateService 图标生成服务
type GenerateService struct{}

// GenerateResult 生成结果（返回给前端）
type GenerateResult struct {
	ImageBase64  string `json:"imageBase64"`
	HistoryID    int64  `json:"historyId"`
	ThinkingText string `json:"thinkingText"`
	LatencyMs    int64  `json:"latencyMs"`
}

// Generate 生成图标（taskID 用于事件路由，支持并发）
func (s *GenerateService) Generate(taskID string, prompt string) (*GenerateResult, error) {
	ctx := context.Background()
	startTime := time.Now()

	// 通过 Wails 事件推送推理文本到前端（携带 taskID）
	app := application.Get()
	onThinking := func(text string) {
		if app != nil {
			app.Event.Emit("generate:thinking", taskID, text)
		}
	}

	result, err := generator.Generate(ctx, prompt, onThinking)
	latencyMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return nil, err
	}

	// 生成缩略图 (128x128)
	thumbData, err := makeThumbnail(result.ImageData, 128)
	if err != nil {
		thumbData = nil
	}

	// 保存到历史记录
	db := database.DB()
	providerName := config.Get("provider")
	modelName := config.Get("model")
	if providerName == "openrouter" {
		modelName = config.Get("openrouter_model")
	} else if providerName == "custom" {
		modelName = config.Get("custom_model")
	}

	res, dbErr := db.Exec(
		`INSERT INTO history (prompt, provider, model, image_data, thumb_data, thinking_text, latency_ms, image_size)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		prompt, providerName, modelName, result.ImageData, thumbData,
		result.ThinkingText, latencyMs, len(result.ImageData),
	)
	if dbErr != nil {
		log.Printf("save history error: %v", dbErr)
		return nil, fmt.Errorf("save history: %w", dbErr)
	}

	historyID, _ := res.LastInsertId()
	b64 := base64.StdEncoding.EncodeToString(result.ImageData)

	return &GenerateResult{
		ImageBase64:  b64,
		HistoryID:    historyID,
		ThinkingText: result.ThinkingText,
		LatencyMs:    latencyMs,
	}, nil
}

// GetImageData 获取历史图片原始数据（供导出使用）
func (s *GenerateService) GetImageData(historyID int64) ([]byte, error) {
	db := database.DB()
	var data []byte
	err := db.QueryRow("SELECT image_data FROM history WHERE id = ?", historyID).Scan(&data)
	if err != nil {
		return nil, fmt.Errorf("image not found: %w", err)
	}
	return data, nil
}

// GenerateAsset 生成应用商店素材（banner/screenshot，支持参考图）
func (s *GenerateService) GenerateAsset(taskID string, prompt string, assetType string, targetSpec string, refImageBase64 string) (*GenerateResult, error) {
	ctx := context.Background()
	startTime := time.Now()

	// 解析参考图
	var refImages [][]byte
	if refImageBase64 != "" {
		imgData, err := base64.StdEncoding.DecodeString(refImageBase64)
		if err != nil {
			return nil, fmt.Errorf("decode ref image: %w", err)
		}
		refImages = [][]byte{imgData}
	}

	// 确定宽高比（支持预定义规格和 custom_WxH 两种格式）
	aspectRatio := "16:9"
	if strings.HasPrefix(targetSpec, "custom_") {
		// 从自定义尺寸推算最近的 Gemini 支持宽高比
		parts := strings.SplitN(targetSpec[7:], "x", 2)
		if len(parts) == 2 {
			w, e1 := strconv.Atoi(parts[0])
			h, e2 := strconv.Atoi(parts[1])
			if e1 == nil && e2 == nil && h > 0 {
				aspectRatio = closestAspectRatio(w, h)
			}
		}
	} else if spec, ok := exporter.StoreAssetSpecs[targetSpec]; ok {
		aspectRatio = spec.AspectRatio
	}
	if assetType == "screenshot" && aspectRatio == "16:9" {
		aspectRatio = "9:16"
	}

	// 推送思考文本到前端
	app := application.Get()
	onThinking := func(text string) {
		if app != nil {
			app.Event.Emit("generate:thinking", taskID, text)
		}
	}

	result, err := generator.GenerateAsset(ctx, prompt, refImages, aspectRatio, assetType, onThinking)
	latencyMs := time.Since(startTime).Milliseconds()

	if err != nil {
		return nil, err
	}

	// 生成缩略图 (128x128)
	thumbData, err := makeThumbnail(result.ImageData, 128)
	if err != nil {
		thumbData = nil
	}

	// 保存到历史记录（含 asset_type / aspect_ratio / target_spec）
	db := database.DB()
	providerName := config.Get("provider")
	modelName := config.Get("model")
	if providerName == "openrouter" {
		modelName = config.Get("openrouter_model")
	} else if providerName == "custom" {
		modelName = config.Get("custom_model")
	}

	res, dbErr := db.Exec(
		`INSERT INTO history (prompt, provider, model, image_data, thumb_data, thinking_text, latency_ms, image_size, asset_type, aspect_ratio, target_spec)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		prompt, providerName, modelName, result.ImageData, thumbData,
		result.ThinkingText, latencyMs, len(result.ImageData),
		assetType, aspectRatio, targetSpec,
	)
	if dbErr != nil {
		log.Printf("save history error: %v", dbErr)
		return nil, fmt.Errorf("save history: %w", dbErr)
	}

	historyID, _ := res.LastInsertId()
	b64 := base64.StdEncoding.EncodeToString(result.ImageData)

	return &GenerateResult{
		ImageBase64:  b64,
		HistoryID:    historyID,
		ThinkingText: result.ThinkingText,
		LatencyMs:    latencyMs,
	}, nil
}

// closestAspectRatio 将任意宽高映射为 Gemini 支持的最近宽高比
// 支持: "1:1" "3:4" "4:3" "9:16" "16:9"
func closestAspectRatio(w, h int) string {
	if w <= 0 || h <= 0 {
		return "16:9"
	}
	ratio := float64(w) / float64(h)
	candidates := []struct {
		label string
		r     float64
	}{
		{"1:1", 1.0},
		{"3:4", 3.0 / 4.0},
		{"4:3", 4.0 / 3.0},
		{"9:16", 9.0 / 16.0},
		{"16:9", 16.0 / 9.0},
	}
	best := candidates[0].label
	minDiff := math.MaxFloat64
	for _, c := range candidates {
		if d := math.Abs(ratio - c.r); d < minDiff {
			minDiff = d
			best = c.label
		}
	}
	return best
}

func makeThumbnail(imgData []byte, size int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
