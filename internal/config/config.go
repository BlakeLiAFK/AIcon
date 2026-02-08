package config

import (
	"aicon/internal/database"
)

// 默认配置
var defaults = map[string]string{
	"provider":   "google",
	"api_key":    "",
	"api_url":    "",
	"model":      "gemini-2.5-flash-image",
	"language":   "zh-CN",
	"proxy_type": "none",
	"proxy_addr": "",
	"theme":      "system",
	"image_size": "1024",
	// OpenRouter 配置
	"openrouter_api_key": "",
	"openrouter_model":   "google/gemini-2.5-flash-image",
	// 自定义供应商配置
	"custom_api_key": "",
	"custom_api_url": "",
	"custom_model":   "",
}

// Get 获取配置值
func Get(key string) string {
	db := database.DB()
	var val string
	err := db.QueryRow("SELECT value FROM config WHERE key = ?", key).Scan(&val)
	if err != nil {
		if d, ok := defaults[key]; ok {
			return d
		}
		return ""
	}
	return val
}

// Set 设置配置值
func Set(key, value string) error {
	db := database.DB()
	_, err := db.Exec(
		"INSERT INTO config (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = ?",
		key, value, value,
	)
	return err
}

// GetAll 获取全部配置
func GetAll() map[string]string {
	result := make(map[string]string)
	// 先填充默认值
	for k, v := range defaults {
		result[k] = v
	}
	// 再用数据库值覆盖
	db := database.DB()
	rows, err := db.Query("SELECT key, value FROM config")
	if err != nil {
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if rows.Scan(&k, &v) == nil {
			result[k] = v
		}
	}
	return result
}

// SetBatch 批量设置配置
func SetBatch(items map[string]string) error {
	db := database.DB()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare("INSERT INTO config (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	for k, v := range items {
		if _, err := stmt.Exec(k, v, v); err != nil {
			return err
		}
	}
	return tx.Commit()
}
