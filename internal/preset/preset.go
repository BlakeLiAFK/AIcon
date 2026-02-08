package preset

import (
	"aicon/internal/database"
)

// BuiltinPresets 内置预设列表
// 采用叙事风格描述，适配 Gemini 2.5 Flash Image 模型
var BuiltinPresets = []database.Preset{
	// 扁平风格
	{NameZh: "扁平极简", NameEn: "Flat Minimal", Category: "flat",
		PromptTmpl: "A flat design icon featuring {subject} rendered as a simple geometric silhouette. " +
			"The design uses a single bold accent color against a clean solid background. " +
			"No gradients or shadows — just crisp edges and pure shapes that convey the subject instantly.",
		Tags: "flat,minimal,clean"},
	{NameZh: "扁平多彩", NameEn: "Flat Colorful", Category: "flat",
		PromptTmpl: "A vibrant flat design icon of {subject} built from bold geometric shapes in bright, saturated colors. " +
			"Multiple vivid hues sit side by side with clean hard edges, creating a playful and energetic composition. " +
			"The style is modern and cheerful with solid color fills and no gradients.",
		Tags: "flat,colorful,vibrant"},

	// 3D 风格
	{NameZh: "3D 光泽", NameEn: "3D Glossy", Category: "3d",
		PromptTmpl: "A 3D rendered icon of {subject} with a polished glossy surface that catches soft studio light. " +
			"Gentle reflections and highlights give the form a premium glass-like quality. " +
			"The object sits on a subtle gradient background with a delicate drop shadow beneath it, " +
			"in the style of modern macOS Big Sur icons.",
		Tags: "3d,glossy,modern"},
	{NameZh: "3D 粘土", NameEn: "3D Clay", Category: "3d",
		PromptTmpl: "A charming 3D clay sculpture of {subject} with a soft matte finish in warm pastel tones. " +
			"The rounded, pillowy forms have a handmade tactile quality, lit by gentle studio lighting " +
			"that creates soft shadows. The overall feel is cute, friendly, and inviting.",
		Tags: "3d,clay,cute"},

	// 拟态风格
	{NameZh: "拟物质感", NameEn: "Skeuomorphic", Category: "skeuomorphic",
		PromptTmpl: "A richly detailed skeuomorphic icon of {subject} with realistic material textures — " +
			"brushed metal, polished leather, or fine wood grain. Multiple layers of depth are created through " +
			"carefully placed highlights, ambient occlusion shadows, and subtle inner glows. " +
			"The icon feels like a physical object you could reach out and touch.",
		Tags: "skeuomorphic,realistic,detailed"},

	// 像素风格
	{NameZh: "像素复古", NameEn: "Pixel Retro", Category: "pixel",
		PromptTmpl: "A pixel art icon of {subject} drawn in a retro 16-bit video game style. " +
			"Each pixel is deliberately placed using a limited palette of 12 to 16 colors. " +
			"The edges are intentionally blocky and crisp, evoking nostalgic arcade game graphics " +
			"from the 1990s era.",
		Tags: "pixel,retro,8bit"},

	// 线性风格
	{NameZh: "线条轮廓", NameEn: "Line Outline", Category: "line",
		PromptTmpl: "A minimalist line-art icon of {subject} drawn with thin, consistent-weight strokes " +
			"on a clean white background. The design is monochrome — using only a single dark color — " +
			"and captures the essence of the subject through elegant, continuous outlines " +
			"with just enough detail to be immediately recognizable.",
		Tags: "line,outline,minimal"},

	// 渐变风格
	{NameZh: "渐变流彩", NameEn: "Gradient Flow", Category: "gradient",
		PromptTmpl: "An icon of {subject} presented as a clean white silhouette floating over a rich, " +
			"flowing gradient background that transitions smoothly from deep purple through electric blue to warm pink. " +
			"The gradient feels luminous and alive, while the subject shape remains simple and immediately readable.",
		Tags: "gradient,colorful,modern"},
	{NameZh: "渐变玻璃", NameEn: "Gradient Glass", Category: "gradient",
		PromptTmpl: "A glassmorphism icon of {subject} composed of translucent frosted-glass layers " +
			"stacked with subtle depth. A soft, colorful gradient glows behind the glass panels, " +
			"and a gentle gaussian blur creates a modern, ethereal feel. Thin white borders " +
			"outline each glass element.",
		Tags: "gradient,glass,modern"},

	// 暗色主题
	{NameZh: "暗色霓虹", NameEn: "Dark Neon", Category: "dark",
		PromptTmpl: "An icon of {subject} glowing with bright neon outlines against a deep dark background. " +
			"Electric blue and vivid magenta neon tubes trace the shape of the subject, casting a soft colored glow " +
			"onto the surrounding darkness. The style is bold, futuristic, and inspired by cyberpunk aesthetics.",
		Tags: "dark,neon,cyberpunk"},
	{NameZh: "暗色极简", NameEn: "Dark Minimal", Category: "dark",
		PromptTmpl: "An ultra-minimal icon of {subject} rendered as a subtle silver or white element " +
			"on a deep matte black background. The design is refined and understated, using negative space " +
			"and a single accent tone to create an elegant, premium dark-themed composition.",
		Tags: "dark,minimal,elegant"},

	// 手绘风格
	{NameZh: "水彩手绘", NameEn: "Watercolor", Category: "handdrawn",
		PromptTmpl: "A watercolor painting style icon of {subject} with soft, flowing brush strokes " +
			"and gentle pigment bleeds on a white background. The colors blend naturally at their edges, " +
			"creating a warm, artistic, hand-painted feeling. Delicate color washes give the illustration " +
			"a light, airy quality.",
		Tags: "watercolor,handdrawn,artistic"},

	// 卡通风格
	{NameZh: "可爱卡通", NameEn: "Kawaii Cartoon", Category: "cartoon",
		PromptTmpl: "A kawaii-style cartoon icon of {subject} with an adorable round face, large sparkling eyes, " +
			"and a cheerful expression. The character is drawn in soft pastel colors with clean black outlines " +
			"and a slightly chibi proportion. The overall mood is sweet, friendly, and heartwarming.",
		Tags: "kawaii,cartoon,cute"},
	{NameZh: "扁平卡通", NameEn: "Flat Cartoon", Category: "cartoon",
		PromptTmpl: "A flat cartoon illustration icon of {subject} with bold black outlines, bright primary colors, " +
			"and a fun, approachable character design. The shapes are simplified and graphic, " +
			"like a modern vector illustration you might see in a children's app or a friendly brand mascot.",
		Tags: "cartoon,flat,fun"},

	// 科技风格
	{NameZh: "科技几何", NameEn: "Tech Geometric", Category: "tech",
		PromptTmpl: "A technology-inspired icon of {subject} constructed from precise geometric shapes — " +
			"hexagons, circuits, or crystalline facets. The color palette is cool blue and white with " +
			"subtle metallic accents. The design feels professional, structured, and data-driven, " +
			"like a modern SaaS product icon.",
		Tags: "tech,geometric,professional"},
	{NameZh: "科技未来", NameEn: "Tech Futuristic", Category: "tech",
		PromptTmpl: "A futuristic icon of {subject} with a sleek holographic surface that shifts between " +
			"iridescent blues, purples, and greens. The form has a polished chrome finish with sharp, " +
			"aerodynamic edges. Soft ambient light reflects off the surface, giving it a premium, " +
			"next-generation technology aesthetic.",
		Tags: "tech,futuristic,premium"},

	// 自然风格
	{NameZh: "自然有机", NameEn: "Natural Organic", Category: "nature",
		PromptTmpl: "A nature-inspired icon of {subject} surrounded by delicate botanical elements — " +
			"soft green leaves, tiny flowers, or vine tendrils. The palette uses warm earth tones " +
			"of sage green, terracotta, and cream. The design evokes a handcrafted, eco-friendly feeling " +
			"with organic curves and natural textures.",
		Tags: "nature,organic,eco"},
}

// InitBuiltinPresets 初始化/更新内置预设到数据库
// 每次启动时清除旧的内置预设并重新插入，确保模板始终与代码同步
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
		"INSERT INTO presets (name_zh, name_en, category, prompt_tmpl, tags, is_builtin) VALUES (?, ?, ?, ?, ?, 1)",
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range BuiltinPresets {
		if _, err := stmt.Exec(p.NameZh, p.NameEn, p.Category, p.PromptTmpl, p.Tags); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetAll 获取所有预设
func GetAll() ([]database.Preset, error) {
	db := database.DB()
	rows, err := db.Query("SELECT id, name_zh, name_en, category, prompt_tmpl, tags, is_builtin FROM presets ORDER BY is_builtin DESC, id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &p.Category, &p.PromptTmpl, &p.Tags, &p.IsBuiltin); err != nil {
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
		"SELECT id, name_zh, name_en, category, prompt_tmpl, tags, is_builtin FROM presets WHERE category = ? ORDER BY id ASC",
		category,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &p.Category, &p.PromptTmpl, &p.Tags, &p.IsBuiltin); err != nil {
			continue
		}
		presets = append(presets, p)
	}
	return presets, nil
}

// GetCategories 获取所有分类
func GetCategories() []Category {
	return []Category{
		{Key: "flat", NameZh: "扁平", NameEn: "Flat"},
		{Key: "3d", NameZh: "3D", NameEn: "3D"},
		{Key: "skeuomorphic", NameZh: "拟态", NameEn: "Skeuomorphic"},
		{Key: "pixel", NameZh: "像素", NameEn: "Pixel"},
		{Key: "line", NameZh: "线性", NameEn: "Line"},
		{Key: "gradient", NameZh: "渐变", NameEn: "Gradient"},
		{Key: "dark", NameZh: "暗色", NameEn: "Dark"},
		{Key: "handdrawn", NameZh: "手绘", NameEn: "Hand-drawn"},
		{Key: "cartoon", NameZh: "卡通", NameEn: "Cartoon"},
		{Key: "tech", NameZh: "科技", NameEn: "Tech"},
		{Key: "nature", NameZh: "自然", NameEn: "Nature"},
	}
}

// Category 预设分类
type Category struct {
	Key    string `json:"key"`
	NameZh string `json:"nameZh"`
	NameEn string `json:"nameEn"`
}
