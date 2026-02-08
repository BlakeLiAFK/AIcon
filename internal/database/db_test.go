package database

import (
	"testing"
)

func TestInitAndMigrate(t *testing.T) {
	tmpDir := t.TempDir()
	if err := Init(tmpDir); err != nil {
		t.Fatal("init:", err)
	}
	defer Close()

	d := DB()
	if d == nil {
		t.Fatal("DB() returned nil")
	}

	// 验证表存在
	tables := []string{"config", "history", "presets"}
	for _, table := range tables {
		var count int
		err := d.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		if err != nil {
			t.Errorf("query table %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("table %s not found", table)
		}
	}

	// 测试 config CRUD
	_, err := d.Exec("INSERT INTO config (key, value) VALUES (?, ?)", "test_key", "test_value")
	if err != nil {
		t.Fatal("insert config:", err)
	}
	var val string
	d.QueryRow("SELECT value FROM config WHERE key = ?", "test_key").Scan(&val)
	if val != "test_value" {
		t.Errorf("expected test_value, got %s", val)
	}

	// 测试 upsert
	_, err = d.Exec("INSERT INTO config (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = ?",
		"test_key", "new_value", "new_value")
	if err != nil {
		t.Fatal("upsert config:", err)
	}
	d.QueryRow("SELECT value FROM config WHERE key = ?", "test_key").Scan(&val)
	if val != "new_value" {
		t.Errorf("expected new_value, got %s", val)
	}

	t.Log("database init and migrate passed")
}
