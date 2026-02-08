package exporter

// PlatformSizes 各平台图标尺寸定义
var PlatformSizes = map[string][]IconSize{
	"ios": {
		{Width: 20, Height: 20, Name: "Icon-20"},
		{Width: 29, Height: 29, Name: "Icon-29"},
		{Width: 40, Height: 40, Name: "Icon-40"},
		{Width: 58, Height: 58, Name: "Icon-29@2x"},
		{Width: 60, Height: 60, Name: "Icon-60"},
		{Width: 76, Height: 76, Name: "Icon-76"},
		{Width: 80, Height: 80, Name: "Icon-40@2x"},
		{Width: 87, Height: 87, Name: "Icon-29@3x"},
		{Width: 120, Height: 120, Name: "Icon-60@2x"},
		{Width: 152, Height: 152, Name: "Icon-76@2x"},
		{Width: 167, Height: 167, Name: "Icon-83.5@2x"},
		{Width: 180, Height: 180, Name: "Icon-60@3x"},
		{Width: 1024, Height: 1024, Name: "Icon-1024"},
	},
	"android": {
		{Width: 48, Height: 48, Name: "mipmap-mdpi/ic_launcher"},
		{Width: 72, Height: 72, Name: "mipmap-hdpi/ic_launcher"},
		{Width: 96, Height: 96, Name: "mipmap-xhdpi/ic_launcher"},
		{Width: 144, Height: 144, Name: "mipmap-xxhdpi/ic_launcher"},
		{Width: 192, Height: 192, Name: "mipmap-xxxhdpi/ic_launcher"},
		{Width: 512, Height: 512, Name: "playstore-icon"},
	},
	"macos": {
		{Width: 16, Height: 16, Name: "icon_16x16"},
		{Width: 32, Height: 32, Name: "icon_16x16@2x"},
		{Width: 32, Height: 32, Name: "icon_32x32"},
		{Width: 64, Height: 64, Name: "icon_32x32@2x"},
		{Width: 128, Height: 128, Name: "icon_128x128"},
		{Width: 256, Height: 256, Name: "icon_128x128@2x"},
		{Width: 256, Height: 256, Name: "icon_256x256"},
		{Width: 512, Height: 512, Name: "icon_256x256@2x"},
		{Width: 512, Height: 512, Name: "icon_512x512"},
		{Width: 1024, Height: 1024, Name: "icon_512x512@2x"},
	},
	"windows": {
		{Width: 16, Height: 16, Name: "icon-16"},
		{Width: 24, Height: 24, Name: "icon-24"},
		{Width: 32, Height: 32, Name: "icon-32"},
		{Width: 48, Height: 48, Name: "icon-48"},
		{Width: 64, Height: 64, Name: "icon-64"},
		{Width: 128, Height: 128, Name: "icon-128"},
		{Width: 256, Height: 256, Name: "icon-256"},
	},
	"linux": {
		{Width: 16, Height: 16, Name: "16x16"},
		{Width: 24, Height: 24, Name: "24x24"},
		{Width: 32, Height: 32, Name: "32x32"},
		{Width: 48, Height: 48, Name: "48x48"},
		{Width: 64, Height: 64, Name: "64x64"},
		{Width: 128, Height: 128, Name: "128x128"},
		{Width: 256, Height: 256, Name: "256x256"},
		{Width: 512, Height: 512, Name: "512x512"},
	},
	"web": {
		{Width: 16, Height: 16, Name: "favicon-16x16"},
		{Width: 32, Height: 32, Name: "favicon-32x32"},
		{Width: 180, Height: 180, Name: "apple-touch-icon"},
		{Width: 192, Height: 192, Name: "android-chrome-192x192"},
		{Width: 512, Height: 512, Name: "android-chrome-512x512"},
	},
}

// IconSize 图标尺寸
type IconSize struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Name   string `json:"name"`
}
