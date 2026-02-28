package preset

// Category 预设分类
type Category struct {
	Key    string `json:"key"`
	NameZh string `json:"nameZh"`
	NameEn string `json:"nameEn"`
}

// GetCategories 获取所有 30 个分类
func GetCategories() []Category {
	return []Category{
		// 设计风格
		{Key: "flat", NameZh: "扁平", NameEn: "Flat"},
		{Key: "3d", NameZh: "3D", NameEn: "3D"},
		{Key: "skeuomorphic", NameZh: "拟态", NameEn: "Skeuomorphic"},
		{Key: "neumorphism", NameZh: "新拟态", NameEn: "Neumorphism"},
		{Key: "glassmorphism", NameZh: "玻璃拟态", NameEn: "Glassmorphism"},
		{Key: "minimal", NameZh: "极简", NameEn: "Minimal"},

		// 色彩与光影
		{Key: "gradient", NameZh: "渐变", NameEn: "Gradient"},
		{Key: "dark", NameZh: "暗色", NameEn: "Dark"},
		{Key: "monochrome", NameZh: "单色", NameEn: "Monochrome"},
		{Key: "glow", NameZh: "发光", NameEn: "Glow"},

		// 绘画与艺术
		{Key: "line", NameZh: "线性", NameEn: "Line"},
		{Key: "handdrawn", NameZh: "手绘", NameEn: "Hand-drawn"},
		{Key: "pixel", NameZh: "像素", NameEn: "Pixel"},
		{Key: "cartoon", NameZh: "卡通", NameEn: "Cartoon"},
		{Key: "abstract", NameZh: "抽象", NameEn: "Abstract"},

		// 材质与纸艺
		{Key: "material", NameZh: "材质", NameEn: "Material"},
		{Key: "paper", NameZh: "纸艺", NameEn: "Paper Art"},

		// 文化与复古
		{Key: "cultural", NameZh: "文化", NameEn: "Cultural"},
		{Key: "retro", NameZh: "复古", NameEn: "Retro"},

		// 科技
		{Key: "tech", NameZh: "科技", NameEn: "Tech"},

		// 自然与奇幻
		{Key: "nature", NameZh: "自然", NameEn: "Nature"},
		{Key: "fantasy", NameZh: "奇幻", NameEn: "Fantasy"},

		// 应用场景
		{Key: "logo", NameZh: "标志", NameEn: "Logo"},
		{Key: "emoji", NameZh: "表情", NameEn: "Emoji"},
		{Key: "game", NameZh: "游戏", NameEn: "Game"},
		{Key: "food", NameZh: "美食", NameEn: "Food"},
		{Key: "season", NameZh: "季节", NameEn: "Season"},

		// 风格延伸
		{Key: "typography", NameZh: "字体", NameEn: "Typography"},
		{Key: "photo", NameZh: "摄影", NameEn: "Photo"},
		{Key: "pattern", NameZh: "图案", NameEn: "Pattern"},
	}
}
