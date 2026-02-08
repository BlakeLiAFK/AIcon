package exporter

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
)

// ICNS OSType 标识符，按尺寸映射
var icnsTypes = map[int]string{
	16:   "icp4", // 16x16
	32:   "icp5", // 32x32
	64:   "icp6", // 64x64
	128:  "ic07", // 128x128
	256:  "ic08", // 256x256
	512:  "ic09", // 512x512
	1024: "ic10", // 1024x1024
}

// generateICNS 生成 macOS ICNS 文件
// ICNS 格式: 'icns' magic + total size + (type + size + png_data)[]
func generateICNS(src image.Image, sizes []IconSize) ([]byte, error) {
	type icnsEntry struct {
		osType  string
		pngData []byte
	}

	// 去重: 相同尺寸只保留一个
	seen := make(map[int]bool)
	var entries []icnsEntry

	for _, s := range sizes {
		if seen[s.Width] {
			continue
		}
		osType, ok := icnsTypes[s.Width]
		if !ok {
			continue
		}
		seen[s.Width] = true

		resized := resizeImage(src, s.Width, s.Height)
		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			continue
		}
		entries = append(entries, icnsEntry{
			osType:  osType,
			pngData: buf.Bytes(),
		})
	}

	if len(entries) == 0 {
		return nil, nil
	}

	// 计算总大小
	totalSize := 8 // magic(4) + size(4)
	for _, e := range entries {
		totalSize += 8 + len(e.pngData) // type(4) + size(4) + data
	}

	var out bytes.Buffer

	// Header
	out.WriteString("icns")
	binary.Write(&out, binary.BigEndian, uint32(totalSize))

	// Entries
	for _, e := range entries {
		out.WriteString(e.osType)
		binary.Write(&out, binary.BigEndian, uint32(8+len(e.pngData)))
		out.Write(e.pngData)
	}

	return out.Bytes(), nil
}
