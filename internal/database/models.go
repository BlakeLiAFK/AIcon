package database

import "time"

// HistoryItem 生成历史记录
type HistoryItem struct {
	ID        int64     `json:"id"`
	Prompt    string    `json:"prompt"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	ImageData []byte    `json:"-"`
	ThumbData []byte    `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}

// Preset 预设模板
type Preset struct {
	ID         int64  `json:"id"`
	NameZh     string `json:"nameZh"`
	NameEn     string `json:"nameEn"`
	Category   string `json:"category"`
	PromptTmpl string `json:"promptTmpl"`
	Tags       string `json:"tags"`
	Params     string `json:"params"`
	IsBuiltin  int    `json:"isBuiltin"`
}
