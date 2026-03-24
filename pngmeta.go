package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

// PNGMeta holds metadata extracted from PNG chunks
type PNGMeta struct {
	// IHDR
	Width       uint32 `json:"width"`
	Height      uint32 `json:"height"`
	BitDepth    uint8  `json:"bit_depth"`
	ColorType   uint8  `json:"color_type_raw"`
	ColorTypeS  string `json:"color_type"`
	Compression string `json:"compression"`
	Filter      string `json:"filter"`
	Interlace   string `json:"interlace"`

	// pHYs
	PixelsPerUnitX uint32 `json:"pixels_per_unit_x,omitempty"`
	PixelsPerUnitY uint32 `json:"pixels_per_unit_y,omitempty"`
	PixelUnits     string `json:"pixel_units,omitempty"`

	// Derived DPI from pHYs (if unit is meters)
	DPIX float64 `json:"dpi_x,omitempty"`
	DPIY float64 `json:"dpi_y,omitempty"`

	// gAMA
	Gamma float64 `json:"gamma,omitempty"`

	// sRGB
	SRGBIntent string `json:"srgb_rendering_intent,omitempty"`

	// tIME
	LastModified string `json:"last_modified,omitempty"`

	// tEXt / iTXt / zTXt text chunks
	TextChunks map[string]string `json:"text_chunks,omitempty"`

	// iCCP - raw ICC profile bytes (parsed separately)
	ICCProfileName string `json:"-"`
	ICCProfileData []byte `json:"-"`

	// cHRM - chromaticity
	WhitePointX float64 `json:"white_point_x,omitempty"`
	WhitePointY float64 `json:"white_point_y,omitempty"`
	RedX        float64 `json:"red_x,omitempty"`
	RedY        float64 `json:"red_y,omitempty"`
	GreenX      float64 `json:"green_x,omitempty"`
	GreenY      float64 `json:"green_y,omitempty"`
	BlueX       float64 `json:"blue_x,omitempty"`
	BlueY       float64 `json:"blue_y,omitempty"`
}

var pngSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

func ParsePNGChunks(data []byte) (*PNGMeta, error) {
	if len(data) < 8 || !bytes.Equal(data[:8], pngSignature) {
		return nil, fmt.Errorf("not a PNG file")
	}

	meta := &PNGMeta{
		TextChunks: make(map[string]string),
	}

	offset := 8
	for offset+12 <= len(data) {
		length := binary.BigEndian.Uint32(data[offset : offset+4])
		chunkType := string(data[offset+4 : offset+8])
		chunkEnd := offset + 8 + int(length)

		if chunkEnd > len(data) {
			break
		}

		chunkData := data[offset+8 : chunkEnd]

		switch chunkType {
		case "IHDR":
			parseIHDR(chunkData, meta)
		case "pHYs":
			parsePHYs(chunkData, meta)
		case "gAMA":
			parseGAMA(chunkData, meta)
		case "sRGB":
			parseSRGB(chunkData, meta)
		case "cHRM":
			parseCHRM(chunkData, meta)
		case "tIME":
			parseTIME(chunkData, meta)
		case "tEXt":
			parseTEXT(chunkData, meta)
		case "iTXt":
			parseITXT(chunkData, meta)
		case "zTXt":
			parseZTXT(chunkData, meta)
		case "iCCP":
			parseICCP(chunkData, meta)
		case "IEND":
			break
		}

		// move past chunk: length(4) + type(4) + data(length) + crc(4)
		offset = chunkEnd + 4
	}

	return meta, nil
}

func parseIHDR(data []byte, meta *PNGMeta) {
	if len(data) < 13 {
		return
	}
	meta.Width = binary.BigEndian.Uint32(data[0:4])
	meta.Height = binary.BigEndian.Uint32(data[4:8])
	meta.BitDepth = data[8]
	meta.ColorType = data[9]

	switch data[9] {
	case 0:
		meta.ColorTypeS = "Grayscale"
	case 2:
		meta.ColorTypeS = "RGB"
	case 3:
		meta.ColorTypeS = "Indexed"
	case 4:
		meta.ColorTypeS = "Grayscale with Alpha"
	case 6:
		meta.ColorTypeS = "RGB with Alpha"
	default:
		meta.ColorTypeS = fmt.Sprintf("Unknown (%d)", data[9])
	}

	switch data[10] {
	case 0:
		meta.Compression = "Deflate/Inflate"
	default:
		meta.Compression = fmt.Sprintf("Unknown (%d)", data[10])
	}

	switch data[11] {
	case 0:
		meta.Filter = "Adaptive"
	default:
		meta.Filter = fmt.Sprintf("Unknown (%d)", data[11])
	}

	switch data[12] {
	case 0:
		meta.Interlace = "Noninterlaced"
	case 1:
		meta.Interlace = "Adam7 interlace"
	default:
		meta.Interlace = fmt.Sprintf("Unknown (%d)", data[12])
	}
}

func parsePHYs(data []byte, meta *PNGMeta) {
	if len(data) < 9 {
		return
	}
	meta.PixelsPerUnitX = binary.BigEndian.Uint32(data[0:4])
	meta.PixelsPerUnitY = binary.BigEndian.Uint32(data[4:8])

	switch data[8] {
	case 0:
		meta.PixelUnits = "unknown"
	case 1:
		meta.PixelUnits = "meters"
		// Convert to DPI: pixels/meter * 0.0254 = pixels/inch
		meta.DPIX = float64(meta.PixelsPerUnitX) * 0.0254
		meta.DPIY = float64(meta.PixelsPerUnitY) * 0.0254
	}
}

func parseGAMA(data []byte, meta *PNGMeta) {
	if len(data) < 4 {
		return
	}
	gamma := binary.BigEndian.Uint32(data[0:4])
	meta.Gamma = float64(gamma) / 100000.0
}

func parseSRGB(data []byte, meta *PNGMeta) {
	if len(data) < 1 {
		return
	}
	switch data[0] {
	case 0:
		meta.SRGBIntent = "Perceptual"
	case 1:
		meta.SRGBIntent = "Relative colorimetric"
	case 2:
		meta.SRGBIntent = "Saturation"
	case 3:
		meta.SRGBIntent = "Absolute colorimetric"
	}
}

func parseCHRM(data []byte, meta *PNGMeta) {
	if len(data) < 32 {
		return
	}
	meta.WhitePointX = float64(binary.BigEndian.Uint32(data[0:4])) / 100000.0
	meta.WhitePointY = float64(binary.BigEndian.Uint32(data[4:8])) / 100000.0
	meta.RedX = float64(binary.BigEndian.Uint32(data[8:12])) / 100000.0
	meta.RedY = float64(binary.BigEndian.Uint32(data[12:16])) / 100000.0
	meta.GreenX = float64(binary.BigEndian.Uint32(data[16:20])) / 100000.0
	meta.GreenY = float64(binary.BigEndian.Uint32(data[20:24])) / 100000.0
	meta.BlueX = float64(binary.BigEndian.Uint32(data[24:28])) / 100000.0
	meta.BlueY = float64(binary.BigEndian.Uint32(data[28:32])) / 100000.0
}

func parseTIME(data []byte, meta *PNGMeta) {
	if len(data) < 7 {
		return
	}
	year := binary.BigEndian.Uint16(data[0:2])
	month := data[2]
	day := data[3]
	hour := data[4]
	minute := data[5]
	second := data[6]
	t := time.Date(int(year), time.Month(month), int(day), int(hour), int(minute), int(second), 0, time.UTC)
	meta.LastModified = t.Format(time.RFC3339)
}

func parseTEXT(data []byte, meta *PNGMeta) {
	idx := bytes.IndexByte(data, 0)
	if idx < 0 {
		return
	}
	key := string(data[:idx])
	value := string(data[idx+1:])
	meta.TextChunks[key] = value
}

func parseITXT(data []byte, meta *PNGMeta) {
	idx := bytes.IndexByte(data, 0)
	if idx < 0 {
		return
	}
	key := string(data[:idx])
	// iTXt: keyword\0 compression_flag(1) compression_method(1) language_tag\0 translated_keyword\0 text
	rest := data[idx+1:]
	if len(rest) < 2 {
		return
	}
	// compressionFlag := rest[0]
	// compressionMethod := rest[1]
	rest = rest[2:]
	// skip language tag
	idx = bytes.IndexByte(rest, 0)
	if idx < 0 {
		return
	}
	rest = rest[idx+1:]
	// skip translated keyword
	idx = bytes.IndexByte(rest, 0)
	if idx < 0 {
		return
	}
	text := string(rest[idx+1:])
	meta.TextChunks[key] = text
}

func parseZTXT(data []byte, meta *PNGMeta) {
	idx := bytes.IndexByte(data, 0)
	if idx < 0 {
		return
	}
	key := string(data[:idx])
	if len(data) <= idx+2 {
		return
	}
	// compression method byte, then zlib compressed data
	compressed := data[idx+2:]
	r, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return
	}
	defer r.Close()
	decompressed, err := io.ReadAll(r)
	if err != nil {
		return
	}
	meta.TextChunks[key] = string(decompressed)
}

func parseICCP(data []byte, meta *PNGMeta) {
	idx := bytes.IndexByte(data, 0)
	if idx < 0 {
		return
	}
	meta.ICCProfileName = string(data[:idx])
	if len(data) <= idx+2 {
		return
	}
	// compression method byte, then zlib compressed ICC profile
	compressed := data[idx+2:]
	r, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return
	}
	defer r.Close()
	meta.ICCProfileData, _ = io.ReadAll(r)
}
