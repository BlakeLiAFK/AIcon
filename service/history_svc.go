package service

import (
	"encoding/base64"
	"fmt"
	"time"

	"aicon/internal/database"
)

// HistoryService 历史记录服务
type HistoryService struct{}

// HistoryItem 历史记录项（返回给前端）
type HistoryItem struct {
	ID           int64  `json:"id"`
	Prompt       string `json:"prompt"`
	Provider     string `json:"provider"`
	Model        string `json:"model"`
	ThumbBase64  string `json:"thumbBase64"`
	ThinkingText string `json:"thinkingText"`
	LatencyMs    int64  `json:"latencyMs"`
	ImageSize    int64  `json:"imageSize"`
	CreatedAt    string `json:"createdAt"`
}

// GetList 获取历史记录列表（分页）
func (s *HistoryService) GetList(page, pageSize int) ([]HistoryItem, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	db := database.DB()
	rows, err := db.Query(
		`SELECT id, prompt, provider, model, thumb_data, thinking_text, latency_ms, image_size, created_at
		 FROM history ORDER BY id DESC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HistoryItem
	for rows.Next() {
		var id, latencyMs, imageSize int64
		var prompt, provider, model string
		var thumbData []byte
		var thinkingText string
		var createdAt time.Time
		if err := rows.Scan(&id, &prompt, &provider, &model, &thumbData,
			&thinkingText, &latencyMs, &imageSize, &createdAt); err != nil {
			continue
		}
		item := HistoryItem{
			ID:           id,
			Prompt:       prompt,
			Provider:     provider,
			Model:        model,
			ThinkingText: thinkingText,
			LatencyMs:    latencyMs,
			ImageSize:    imageSize,
			CreatedAt:    createdAt.Format("2006-01-02 15:04:05"),
		}
		if len(thumbData) > 0 {
			item.ThumbBase64 = base64.StdEncoding.EncodeToString(thumbData)
		}
		items = append(items, item)
	}
	return items, nil
}

// GetImageBase64 获取历史图片的 base64
func (s *HistoryService) GetImageBase64(id int64) (string, error) {
	db := database.DB()
	var data []byte
	err := db.QueryRow("SELECT image_data FROM history WHERE id = ?", id).Scan(&data)
	if err != nil {
		return "", fmt.Errorf("not found: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// Delete 删除历史记录
func (s *HistoryService) Delete(id int64) error {
	db := database.DB()
	_, err := db.Exec("DELETE FROM history WHERE id = ?", id)
	return err
}

// GetCount 获取总数
func (s *HistoryService) GetCount() int {
	db := database.DB()
	var count int
	db.QueryRow("SELECT COUNT(*) FROM history").Scan(&count)
	return count
}
