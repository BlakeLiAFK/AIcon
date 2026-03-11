package preset

import (
	"aicon/internal/database"
	"strings"
)

// 全局参数定义（JSON）——所有模板自动包含这 3 个参数
// 前端在渲染时会将全局参数与模板专属参数合并展示
const GlobalParamsJSON = `[
	{"key":"detail","nameZh":"细节度","nameEn":"Detail Level","type":"slider","default":2,"options":[
		{"labelZh":"极简","labelEn":"Ultra Minimal","value":"with absolute minimal detail, reduced to its most essential geometric form"},
		{"labelZh":"简约","labelEn":"Simple","value":"with clean simplified shapes and minimal ornamentation"},
		{"labelZh":"标准","labelEn":"Standard","value":"with a balanced level of detail"},
		{"labelZh":"精细","labelEn":"Detailed","value":"with rich, carefully crafted details and subtle nuances"},
		{"labelZh":"超精细","labelEn":"Ultra Detailed","value":"with extremely intricate, hyper-detailed elements and fine textures"}
	]},
	{"key":"color_richness","nameZh":"色彩丰富度","nameEn":"Color Richness","type":"slider","default":2,"options":[
		{"labelZh":"单色","labelEn":"Monochrome","value":"using a strict monochrome palette of a single hue"},
		{"labelZh":"双色","labelEn":"Duotone","value":"using a limited duotone color scheme of two complementary colors"},
		{"labelZh":"平衡","labelEn":"Balanced","value":"using a harmonious and balanced color palette"},
		{"labelZh":"多彩","labelEn":"Colorful","value":"using a vibrant, multi-colored palette with bold saturated hues"},
		{"labelZh":"极彩","labelEn":"Ultra Vivid","value":"bursting with an ultra-vivid rainbow of highly saturated colors"}
	]},
	{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":2,"options":[
		{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is icy and cool with blue and teal undertones."},
		{"labelZh":"偏冷","labelEn":"Slightly Cool","value":"The tone leans cool with subtle blue-grey undertones."},
		{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
		{"labelZh":"偏暖","labelEn":"Slightly Warm","value":"The tone leans warm with golden amber undertones."},
		{"labelZh":"暖色","labelEn":"Warm","value":"The overall tone is cozy and warm with rich orange and golden hues."}
	]}
]`

// BuiltinPresets 汇总所有内置预设
var BuiltinPresets []database.Preset

func init() {
	BuiltinPresets = append(BuiltinPresets, designTemplates()...)
	BuiltinPresets = append(BuiltinPresets, artTemplates()...)
	BuiltinPresets = append(BuiltinPresets, themeTemplates()...)
	BuiltinPresets = append(BuiltinPresets, bannerTemplates()...)
	BuiltinPresets = append(BuiltinPresets, screenshotTemplates()...)

	// 压缩所有 params JSON 中的多余空白
	for i := range BuiltinPresets {
		BuiltinPresets[i].Params = compactJSON(BuiltinPresets[i].Params)
	}
}

// compactJSON 移除 JSON 中的制表符和多余换行（保持紧凑）
func compactJSON(s string) string {
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\n", "")
	// 压缩多余空格
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(s)
}

// InitBuiltinPresets 初始化/更新内置预设到数据库
func InitBuiltinPresets() error {
	db := database.DB()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 清除旧的内置预设（用户自定义预设 is_builtin=0 不受影响）
	if _, err := tx.Exec("DELETE FROM presets WHERE is_builtin = 1"); err != nil {
		return err
	}

	stmt, err := tx.Prepare(
		"INSERT INTO presets (name_zh, name_en, category, asset_type, prompt_tmpl, tags, params, is_builtin) VALUES (?, ?, ?, ?, ?, ?, ?, 1)",
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range BuiltinPresets {
		if _, err := stmt.Exec(p.NameZh, p.NameEn, p.Category, p.AssetType, p.PromptTmpl, p.Tags, p.Params); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetAll 获取所有预设
func GetAll() ([]database.Preset, error) {
	db := database.DB()
	rows, err := db.Query(
		"SELECT id, name_zh, name_en, category, asset_type, prompt_tmpl, tags, params, is_builtin FROM presets ORDER BY is_builtin DESC, id ASC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &p.Category, &p.AssetType, &p.PromptTmpl, &p.Tags, &p.Params, &p.IsBuiltin); err != nil {
			continue
		}
		presets = append(presets, p)
	}
	return presets, nil
}

// GetByCategory 按分类获取预设
func GetByCategory(category string) ([]database.Preset, error) {
	db := database.DB()
	rows, err := db.Query(
		"SELECT id, name_zh, name_en, category, asset_type, prompt_tmpl, tags, params, is_builtin FROM presets WHERE category = ? ORDER BY id ASC",
		category,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &p.Category, &p.AssetType, &p.PromptTmpl, &p.Tags, &p.Params, &p.IsBuiltin); err != nil {
			continue
		}
		presets = append(presets, p)
	}
	return presets, nil
}

// GetByAssetType 按素材类型获取预设
func GetByAssetType(assetType string) ([]database.Preset, error) {
	db := database.DB()
	rows, err := db.Query(
		"SELECT id, name_zh, name_en, category, asset_type, prompt_tmpl, tags, params, is_builtin FROM presets WHERE asset_type = ? ORDER BY is_builtin DESC, id ASC",
		assetType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &p.Category, &p.AssetType, &p.PromptTmpl, &p.Tags, &p.Params, &p.IsBuiltin); err != nil {
			continue
		}
		presets = append(presets, p)
	}
	return presets, nil
}

// GetGlobalParams 返回全局参数 JSON（前端直接使用）
func GetGlobalParams() string {
	return compactJSON(GlobalParamsJSON)
}
