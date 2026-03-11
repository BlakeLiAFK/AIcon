package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	db   *sql.DB
	once sync.Once
)

// Init 初始化数据库连接并执行迁移
func Init(dataDir string) error {
	var initErr error
	once.Do(func() {
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			initErr = fmt.Errorf("create data dir: %w", err)
			return
		}
		dbPath := filepath.Join(dataDir, "aicon.db")
		var err error
		db, err = sql.Open("sqlite", dbPath+"?_pragma=journal_mode(wal)&_pragma=busy_timeout(5000)")
		if err != nil {
			initErr = fmt.Errorf("open db: %w", err)
			return
		}
		db.SetMaxOpenConns(1)
		if err := migrate(); err != nil {
			initErr = fmt.Errorf("migrate: %w", err)
			return
		}
	})
	return initErr
}

// DB 获取数据库连接
func DB() *sql.DB {
	return db
}

// Close 关闭数据库连接
func Close() {
	if db != nil {
		db.Close()
	}
}

func migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS config (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS history (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			prompt        TEXT NOT NULL,
			provider      TEXT NOT NULL,
			model         TEXT NOT NULL,
			image_data    BLOB,
			thumb_data    BLOB,
			thinking_text TEXT DEFAULT '',
			latency_ms    INTEGER DEFAULT 0,
			image_size    INTEGER DEFAULT 0,
			created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS presets (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			name_zh     TEXT NOT NULL,
			name_en     TEXT NOT NULL,
			category    TEXT NOT NULL,
			prompt_tmpl TEXT NOT NULL,
			tags        TEXT DEFAULT '',
			params      TEXT DEFAULT '',
			is_builtin  INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("exec migration: %w", err)
		}
	}

	// 增量迁移: 为旧表添加新列
	alterMigrations := []string{
		"ALTER TABLE history ADD COLUMN thinking_text TEXT DEFAULT ''",
		"ALTER TABLE history ADD COLUMN latency_ms INTEGER DEFAULT 0",
		"ALTER TABLE history ADD COLUMN image_size INTEGER DEFAULT 0",
		"ALTER TABLE presets ADD COLUMN params TEXT DEFAULT ''",
		"ALTER TABLE history ADD COLUMN asset_type TEXT DEFAULT 'icon'",
		"ALTER TABLE history ADD COLUMN aspect_ratio TEXT DEFAULT '1:1'",
		"ALTER TABLE history ADD COLUMN target_spec TEXT DEFAULT ''",
		"ALTER TABLE presets ADD COLUMN asset_type TEXT DEFAULT 'icon'",
	}
	for _, m := range alterMigrations {
		db.Exec(m) // 忽略错误（列已存在时会报错，这是正常的）
	}

	return nil
}
