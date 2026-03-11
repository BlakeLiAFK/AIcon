package exporter

// AssetSpec 应用商店素材规格
type AssetSpec struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	AspectRatio string `json:"aspectRatio"` // Gemini 兼容比例
	Platform    string `json:"platform"`
	AssetType   string `json:"assetType"` // "banner" or "screenshot"
	NameZh      string `json:"nameZh"`
	NameEn      string `json:"nameEn"`
}

// StoreAssetSpecs 各应用商店素材规格表（key 为规格标识符）
var StoreAssetSpecs = map[string]AssetSpec{
	"google_play_feature": {
		Width: 1024, Height: 500, AspectRatio: "16:9",
		Platform: "Google Play", AssetType: "banner",
		NameZh: "Feature Graphic", NameEn: "Feature Graphic",
	},
	"google_play_phone": {
		Width: 1080, Height: 1920, AspectRatio: "9:16",
		Platform: "Google Play", AssetType: "screenshot",
		NameZh: "手机截图", NameEn: "Phone Screenshot",
	},
	"google_play_tablet": {
		Width: 1200, Height: 1920, AspectRatio: "9:16",
		Platform: "Google Play", AssetType: "screenshot",
		NameZh: "平板截图", NameEn: "Tablet Screenshot",
	},
	"google_play_tv": {
		Width: 1280, Height: 720, AspectRatio: "16:9",
		Platform: "Google Play", AssetType: "banner",
		NameZh: "TV Banner", NameEn: "TV Banner",
	},
	"apple_iphone_67": {
		Width: 1290, Height: 2796, AspectRatio: "9:16",
		Platform: "Apple App Store", AssetType: "screenshot",
		NameZh: "iPhone 6.7\" 截图", NameEn: "iPhone 6.7\" Screenshot",
	},
	"apple_iphone_65": {
		Width: 1284, Height: 2778, AspectRatio: "9:16",
		Platform: "Apple App Store", AssetType: "screenshot",
		NameZh: "iPhone 6.5\" 截图", NameEn: "iPhone 6.5\" Screenshot",
	},
	"apple_ipad_129": {
		Width: 2048, Height: 2732, AspectRatio: "3:4",
		Platform: "Apple App Store", AssetType: "screenshot",
		NameZh: "iPad 12.9\" 截图", NameEn: "iPad 12.9\" Screenshot",
	},
	"ms_hero": {
		Width: 1920, Height: 1080, AspectRatio: "16:9",
		Platform: "Microsoft Store", AssetType: "banner",
		NameZh: "Hero Image", NameEn: "Hero Image",
	},
	"ms_screenshot": {
		Width: 1366, Height: 768, AspectRatio: "16:9",
		Platform: "Microsoft Store", AssetType: "screenshot",
		NameZh: "截图", NameEn: "Screenshot",
	},
	"ms_promo": {
		Width: 2400, Height: 1200, AspectRatio: "16:9",
		Platform: "Microsoft Store", AssetType: "banner",
		NameZh: "Promotional Image", NameEn: "Promotional Image",
	},
	"social_og": {
		Width: 1200, Height: 630, AspectRatio: "16:9",
		Platform: "通用", AssetType: "banner",
		NameZh: "社交分享图 (OG)", NameEn: "Social OG Image",
	},
}

// StoreAssetSpecOrder 规格展示顺序（按平台分组）
var StoreAssetSpecOrder = []string{
	"google_play_feature",
	"google_play_phone",
	"google_play_tablet",
	"google_play_tv",
	"apple_iphone_67",
	"apple_iphone_65",
	"apple_ipad_129",
	"ms_hero",
	"ms_screenshot",
	"ms_promo",
	"social_og",
}
