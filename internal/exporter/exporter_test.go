package exporter

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// 生成测试用 PNG 图片
func makeTestPNG(size int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	// 填充渐变色
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x * 255 / size),
				G: uint8(y * 255 / size),
				B: 128,
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func TestResizeImage(t *testing.T) {
	pngData := makeTestPNG(512)
	src, _, err := image.Decode(bytes.NewReader(pngData))
	if err != nil {
		t.Fatal("decode:", err)
	}

	resized := resizeImage(src, 128, 128)
	bounds := resized.Bounds()
	if bounds.Dx() != 128 || bounds.Dy() != 128 {
		t.Errorf("expected 128x128, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateICO(t *testing.T) {
	pngData := makeTestPNG(256)
	src, _, _ := image.Decode(bytes.NewReader(pngData))

	sizes := PlatformSizes["windows"]
	icoData, err := generateICO(src, sizes)
	if err != nil {
		t.Fatal("generateICO:", err)
	}
	if len(icoData) == 0 {
		t.Fatal("ICO data is empty")
	}
	// 验证 ICO magic bytes
	if icoData[2] != 1 || icoData[3] != 0 {
		t.Error("invalid ICO header")
	}
	t.Logf("ICO size: %d bytes, contains %d images", len(icoData), int(icoData[4])|int(icoData[5])<<8)
}

func TestGenerateICNS(t *testing.T) {
	pngData := makeTestPNG(1024)
	src, _, _ := image.Decode(bytes.NewReader(pngData))

	sizes := PlatformSizes["macos"]
	icnsData, err := generateICNS(src, sizes)
	if err != nil {
		t.Fatal("generateICNS:", err)
	}
	if len(icnsData) == 0 {
		t.Fatal("ICNS data is empty")
	}
	// 验证 ICNS magic bytes
	if string(icnsData[:4]) != "icns" {
		t.Error("invalid ICNS header")
	}
	t.Logf("ICNS size: %d bytes", len(icnsData))
}

func TestExport(t *testing.T) {
	tmpDir := t.TempDir()
	pngData := makeTestPNG(512)

	result, err := Export(ExportRequest{
		ImageData:  pngData,
		Platforms:  []string{"ios", "android", "windows", "macos", "linux", "web"},
		OutputPath: tmpDir,
	})
	if err != nil {
		t.Fatal("export:", err)
	}

	if result.FileCount == 0 {
		t.Fatal("no files exported")
	}
	t.Logf("exported %d files to %s", result.FileCount, result.ZipPath)

	// 验证 ZIP 文件存在且可读
	zipPath := filepath.Join(tmpDir, "AIcon-Export.zip")
	info, err := os.Stat(zipPath)
	if err != nil {
		t.Fatal("zip not found:", err)
	}
	t.Logf("ZIP size: %d bytes", info.Size())

	// 读取 ZIP 内容
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal("open zip:", err)
	}
	defer reader.Close()

	fileNames := []string{}
	for _, f := range reader.File {
		fileNames = append(fileNames, f.Name)
	}
	t.Logf("ZIP contains %d entries", len(fileNames))

	// 验证关键文件存在
	found := map[string]bool{}
	for _, name := range fileNames {
		found[name] = true
	}
	if !found["windows/app.ico"] {
		t.Error("missing windows/app.ico")
	}
	if !found["macos/app.icns"] {
		t.Error("missing macos/app.icns")
	}
}
