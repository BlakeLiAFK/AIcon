package exporter

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
)

// generateICO 生成 Windows ICO 文件
// ICO 格式: ICONDIR header + ICONDIRENTRY[] + PNG data[]
func generateICO(src image.Image, sizes []IconSize) ([]byte, error) {
	type icoEntry struct {
		pngData []byte
		width   int
		height  int
	}

	var entries []icoEntry
	for _, s := range sizes {
		resized := resizeImage(src, s.Width, s.Height)
		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			continue
		}
		entries = append(entries, icoEntry{
			pngData: buf.Bytes(),
			width:   s.Width,
			height:  s.Height,
		})
	}

	if len(entries) == 0 {
		return nil, nil
	}

	var out bytes.Buffer

	// ICONDIR header (6 bytes)
	binary.Write(&out, binary.LittleEndian, uint16(0))              // Reserved
	binary.Write(&out, binary.LittleEndian, uint16(1))              // Type: ICO
	binary.Write(&out, binary.LittleEndian, uint16(len(entries)))   // Count

	// 计算数据偏移: header(6) + entries(16 * count)
	dataOffset := 6 + 16*len(entries)

	// ICONDIRENTRY[] (16 bytes each)
	for _, e := range entries {
		w := uint8(e.width)
		h := uint8(e.height)
		if e.width >= 256 {
			w = 0 // 256 以 0 表示
		}
		if e.height >= 256 {
			h = 0
		}
		out.WriteByte(w)                                                        // Width
		out.WriteByte(h)                                                        // Height
		out.WriteByte(0)                                                        // Color palette
		out.WriteByte(0)                                                        // Reserved
		binary.Write(&out, binary.LittleEndian, uint16(1))                     // Color planes
		binary.Write(&out, binary.LittleEndian, uint16(32))                    // Bits per pixel
		binary.Write(&out, binary.LittleEndian, uint32(len(e.pngData)))        // Data size
		binary.Write(&out, binary.LittleEndian, uint32(dataOffset))            // Data offset
		dataOffset += len(e.pngData)
	}

	// PNG data
	for _, e := range entries {
		out.Write(e.pngData)
	}

	return out.Bytes(), nil
}
