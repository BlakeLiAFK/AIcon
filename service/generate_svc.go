package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"log"
	"time"

	"aicon/internal/config"
	"aicon/internal/database"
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

// Generate 生成图标
func (s *GenerateService) Generate(prompt string) (*GenerateResult, error) {
	ctx := context.Background()
	startTime := time.Now()

	// 通过 Wails 事件推送推理文本到前端
	app := application.Get()
	onThinking := func(text string) {
		if app != nil {
			app.Event.Emit("generate:thinking", text)
		}
	}

	// 通知前端开始生成
	if app != nil {
		app.Event.Emit("generate:started")
	}

	result, err := generator.Generate(ctx, prompt, onThinking)
	latencyMs := time.Since(startTime).Milliseconds()

	if err != nil {
		// 通知前端生成失败
		if app != nil {
			app.Event.Emit("generate:error", err.Error())
		}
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

	// 通知前端生成完成
	if app != nil {
		app.Event.Emit("generate:completed", latencyMs)
	}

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
