package exporter

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// ExportRequest 导出请求
type ExportRequest struct {
	ImageData  []byte   `json:"imageData"`
	Platforms  []string `json:"platforms"`
	OutputPath string   `json:"outputPath"`
}

// ExportResult 导出结果
type ExportResult struct {
	ZipPath   string `json:"zipPath"`
	FileCount int    `json:"fileCount"`
}

// Export 导出全平台图标到 ZIP
func Export(req ExportRequest) (*ExportResult, error) {
	// 解码原始 PNG
	srcImg, _, err := image.Decode(bytes.NewReader(req.ImageData))
	if err != nil {
		return nil, fmt.Errorf("decode source image: %w", err)
	}

	zipPath := filepath.Join(req.OutputPath, "AIcon-Export.zip")
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return nil, fmt.Errorf("create zip: %w", err)
	}
	defer zipFile.Close()

	zw := zip.NewWriter(zipFile)
	defer zw.Close()

	fileCount := 0

	for _, platform := range req.Platforms {
		sizes, ok := PlatformSizes[platform]
		if !ok {
			continue
		}

		switch platform {
		case "windows":
			// 生成 ICO 文件
			icoData, err := generateICO(srcImg, sizes)
			if err == nil {
				w, _ := zw.Create("windows/app.ico")
				w.Write(icoData)
				fileCount++
			}
			// 同时也导出各尺寸 PNG
			for _, s := range sizes {
				resized := resizeImage(srcImg, s.Width, s.Height)
				var buf bytes.Buffer
				png.Encode(&buf, resized)
				w, _ := zw.Create(fmt.Sprintf("windows/%s.png", s.Name))
				w.Write(buf.Bytes())
				fileCount++
			}

		case "macos":
			// 生成 ICNS 文件
			icnsData, err := generateICNS(srcImg, sizes)
			if err == nil {
				w, _ := zw.Create("macos/app.icns")
				w.Write(icnsData)
				fileCount++
			}
			// 同时导出 iconset 目录的 PNG
			for _, s := range sizes {
				resized := resizeImage(srcImg, s.Width, s.Height)
				var buf bytes.Buffer
				png.Encode(&buf, resized)
				w, _ := zw.Create(fmt.Sprintf("macos/AppIcon.iconset/%s.png", s.Name))
				w.Write(buf.Bytes())
				fileCount++
			}

		default:
			// iOS/Android/Linux/Web 导出 PNG 集合
			for _, s := range sizes {
				resized := resizeImage(srcImg, s.Width, s.Height)
				var buf bytes.Buffer
				png.Encode(&buf, resized)

				dir := platform
				name := s.Name
				// Android 需要子目录
				if platform == "android" && strings.Contains(s.Name, "/") {
					parts := strings.SplitN(s.Name, "/", 2)
					dir = filepath.Join(platform, parts[0])
					name = parts[1]
				}
				w, _ := zw.Create(fmt.Sprintf("%s/%s.png", dir, name))
				w.Write(buf.Bytes())
				fileCount++
			}
		}
	}

	return &ExportResult{ZipPath: zipPath, FileCount: fileCount}, nil
}

// AssetExportRequest 素材导出请求
type AssetExportRequest struct {
	ImageData  []byte
	TargetSpec AssetSpec
	OutputPath string
	SpecKey    string
}

// ExportAsset 导出单个应用商店素材（调整尺寸后保存为 PNG）
func ExportAsset(req AssetExportRequest) (*ExportResult, error) {
	srcImg, _, err := image.Decode(bytes.NewReader(req.ImageData))
	if err != nil {
		return nil, fmt.Errorf("decode source image: %w", err)
	}

	// 按目标规格缩放
	resized := resizeImage(srcImg, req.TargetSpec.Width, req.TargetSpec.Height)

	// 构造输出文件名
	filename := fmt.Sprintf("%s_%dx%d.png", req.SpecKey, req.TargetSpec.Width, req.TargetSpec.Height)
	outPath := filepath.Join(req.OutputPath, filename)

	f, err := os.Create(outPath)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if err := png.Encode(f, resized); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}

	return &ExportResult{ZipPath: outPath, FileCount: 1}, nil
}

// resizeImage 使用高质量 Lanczos 缩放
func resizeImage(src image.Image, width, height int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}
