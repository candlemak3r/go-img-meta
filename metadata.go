package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"path/filepath"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
)

type ImageMetadata struct {
	// Basic
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	FileType    string `json:"file_type"`
	Format      string `json:"format"`
	ContentType string `json:"content_type"`
	FileSize    int    `json:"file_size_bytes"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`

	// Image structure (from PNG IHDR or similar)
	BitDepth    int    `json:"bit_depth,omitempty"`
	ColorType   string `json:"color_type,omitempty"`
	Compression string `json:"compression,omitempty"`
	Filter      string `json:"filter,omitempty"`
	Interlace   string `json:"interlace,omitempty"`

	// Physical dimensions
	PixelsPerUnitX int     `json:"pixels_per_unit_x,omitempty"`
	PixelsPerUnitY int     `json:"pixels_per_unit_y,omitempty"`
	PixelUnits     string  `json:"pixel_units,omitempty"`
	DPIX           float64 `json:"dpi_x,omitempty"`
	DPIY           float64 `json:"dpi_y,omitempty"`

	// PNG specific
	Gamma      float64 `json:"gamma,omitempty"`
	SRGBIntent string  `json:"srgb_rendering_intent,omitempty"`

	// EXIF - Camera
	CameraMake   string `json:"camera_make,omitempty"`
	CameraModel  string `json:"camera_model,omitempty"`
	Software     string `json:"software,omitempty"`
	DateTime     string `json:"date_time,omitempty"`
	DateOriginal string `json:"date_original,omitempty"`
	UserComment  string `json:"user_comment,omitempty"`

	// EXIF - Exposure
	ExposureTime    string `json:"exposure_time,omitempty"`
	FNumber         string `json:"f_number,omitempty"`
	ISO             int    `json:"iso,omitempty"`
	FocalLength     string `json:"focal_length,omitempty"`
	Flash           string `json:"flash,omitempty"`
	ExposureProgram string `json:"exposure_program,omitempty"`
	MeteringMode    string `json:"metering_mode,omitempty"`
	WhiteBalance    string `json:"white_balance,omitempty"`

	// EXIF - Pixel dimensions (from EXIF, can differ from actual)
	PixelXDimension int `json:"pixel_x_dimension,omitempty"`
	PixelYDimension int `json:"pixel_y_dimension,omitempty"`

	// GPS
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	Altitude  *float64 `json:"altitude,omitempty"`

	// Color & Resolution (EXIF)
	ColorSpace  string `json:"color_space,omitempty"`
	Orientation string `json:"orientation,omitempty"`
	XResolution string `json:"x_resolution,omitempty"`
	YResolution string `json:"y_resolution,omitempty"`
	ResUnit     string `json:"resolution_unit,omitempty"`

	// Other EXIF
	ImageDescription string `json:"image_description,omitempty"`
	Artist           string `json:"artist,omitempty"`
	Copyright        string `json:"copyright,omitempty"`

	// ICC Profile
	ICCProfile *ICCProfile `json:"icc_profile,omitempty"`

	// PNG text chunks
	TextChunks map[string]string `json:"text_chunks,omitempty"`

	// All raw EXIF tags
	RawEXIF map[string]string `json:"raw_exif,omitempty"`
}

func ExtractMetadata(img DownloadedImage) ImageMetadata {
	meta := ImageMetadata{
		URL:      img.URL,
		Filename: filepath.Base(img.FilePath),
		FileSize: len(img.Data),
	}

	// Detect content type
	meta.ContentType = http.DetectContentType(img.Data)

	// Decode image dimensions
	cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
	if err == nil {
		meta.Width = cfg.Width
		meta.Height = cfg.Height
		meta.Format = format
	} else {
		meta.Format = guessFormat(img.FilePath)
	}

	// File type from extension
	meta.FileType = fileType(img.FilePath)

	// Format-specific deep parsing
	if isPNG(img.Data) {
		extractPNGMeta(img.Data, &meta)
	}

	// Extract EXIF (works for JPEG and some other formats)
	extractEXIF(img.Data, &meta)

	return meta
}

func isPNG(data []byte) bool {
	return len(data) >= 8 && bytes.Equal(data[:8], pngSignature)
}

func extractPNGMeta(data []byte, meta *ImageMetadata) {
	png, err := ParsePNGChunks(data)
	if err != nil {
		return
	}

	meta.BitDepth = int(png.BitDepth)
	meta.ColorType = png.ColorTypeS
	meta.Compression = png.Compression
	meta.Filter = png.Filter
	meta.Interlace = png.Interlace

	if png.PixelsPerUnitX > 0 {
		meta.PixelsPerUnitX = int(png.PixelsPerUnitX)
		meta.PixelsPerUnitY = int(png.PixelsPerUnitY)
		meta.PixelUnits = png.PixelUnits
		meta.DPIX = png.DPIX
		meta.DPIY = png.DPIY
	}

	if png.Gamma > 0 {
		meta.Gamma = png.Gamma
	}
	if png.SRGBIntent != "" {
		meta.SRGBIntent = png.SRGBIntent
	}

	if len(png.TextChunks) > 0 {
		meta.TextChunks = png.TextChunks
	}

	// Parse embedded ICC profile
	if len(png.ICCProfileData) > 0 {
		meta.ICCProfile = ParseICCProfile(png.ICCProfileData)
	}
}

func extractEXIF(data []byte, meta *ImageMetadata) {
	x, err := exif.Decode(bytes.NewReader(data))
	if err != nil {
		return
	}

	meta.RawEXIF = make(map[string]string)
	x.Walk(exifWalker(meta.RawEXIF))

	// Camera info
	meta.CameraMake = getExifString(x, exif.Make)
	meta.CameraModel = getExifString(x, exif.Model)
	meta.Software = getExifString(x, exif.Software)
	meta.DateTime = getExifString(x, exif.DateTime)
	meta.DateOriginal = getExifString(x, exif.DateTimeOriginal)
	meta.UserComment = getExifString(x, exif.UserComment)

	// Exposure
	meta.ExposureTime = getExifRational(x, exif.ExposureTime)
	meta.FNumber = getExifRational(x, exif.FNumber)
	meta.FocalLength = getExifRational(x, exif.FocalLength)
	meta.Flash = getExifString(x, exif.Flash)
	meta.ExposureProgram = decodeExposureProgram(getExifInt(x, exif.ExposureProgram))
	meta.MeteringMode = decodeMeteringMode(getExifInt(x, exif.MeteringMode))
	meta.WhiteBalance = decodeWhiteBalance(getExifInt(x, exif.WhiteBalance))

	if iso, err := x.Get(exif.ISOSpeedRatings); err == nil {
		if v, err := iso.Int(0); err == nil {
			meta.ISO = v
		}
	}

	// Pixel dimensions from EXIF
	if pxd := getExifInt(x, exif.PixelXDimension); pxd > 0 {
		meta.PixelXDimension = pxd
	}
	if pyd := getExifInt(x, exif.PixelYDimension); pyd > 0 {
		meta.PixelYDimension = pyd
	}

	// GPS
	lat, lon, err := x.LatLong()
	if err == nil {
		meta.Latitude = &lat
		meta.Longitude = &lon
	}
	if alt, err := getExifFloat(x, exif.GPSAltitude); err == nil {
		meta.Altitude = &alt
	}

	// Color & orientation
	meta.ColorSpace = decodeColorSpace(getExifInt(x, exif.ColorSpace))
	meta.Orientation = decodeOrientation(getExifInt(x, exif.Orientation))
	meta.XResolution = getExifRational(x, exif.XResolution)
	meta.YResolution = getExifRational(x, exif.YResolution)
	meta.ResUnit = decodeResolutionUnit(getExifInt(x, exif.ResolutionUnit))

	// Other
	meta.ImageDescription = getExifString(x, exif.ImageDescription)
	meta.Artist = getExifString(x, exif.Artist)
	meta.Copyright = getExifString(x, exif.Copyright)
}

func fileType(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".jpg", ".jpeg":
		return "JPEG"
	case ".png":
		return "PNG"
	case ".gif":
		return "GIF"
	case ".webp":
		return "WebP"
	case ".bmp":
		return "BMP"
	case ".tiff", ".tif":
		return "TIFF"
	case ".svg":
		return "SVG"
	case ".ico":
		return "ICO"
	case ".avif":
		return "AVIF"
	default:
		return ext
	}
}

// exifWalker collects all EXIF tags into a map
type exifWalker map[string]string

func (w exifWalker) Walk(name exif.FieldName, tag *tiff.Tag) error {
	w[string(name)] = tag.String()
	return nil
}

func getExifString(x *exif.Exif, field exif.FieldName) string {
	tag, err := x.Get(field)
	if err != nil {
		return ""
	}
	s, err := tag.StringVal()
	if err != nil {
		return tag.String()
	}
	return s
}

func getExifInt(x *exif.Exif, field exif.FieldName) int {
	tag, err := x.Get(field)
	if err != nil {
		return -1
	}
	v, err := tag.Int(0)
	if err != nil {
		return -1
	}
	return v
}

func getExifRational(x *exif.Exif, field exif.FieldName) string {
	tag, err := x.Get(field)
	if err != nil {
		return ""
	}
	n, d, err := tag.Rat2(0)
	if err != nil {
		return tag.String()
	}
	if d == 0 {
		return tag.String()
	}
	if d == 1 {
		return fmt.Sprintf("%d", n)
	}
	if n == 1 {
		return fmt.Sprintf("1/%d", d)
	}
	val := float64(n) / float64(d)
	if val == math.Trunc(val) {
		return fmt.Sprintf("%.0f", val)
	}
	return fmt.Sprintf("%.2f", val)
}

func getExifFloat(x *exif.Exif, field exif.FieldName) (float64, error) {
	tag, err := x.Get(field)
	if err != nil {
		return 0, err
	}
	n, d, err := tag.Rat2(0)
	if err != nil {
		return 0, err
	}
	if d == 0 {
		return 0, fmt.Errorf("zero denominator")
	}
	return float64(n) / float64(d), nil
}

func guessFormat(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".jpg", ".jpeg":
		return "jpeg"
	case ".png":
		return "png"
	case ".gif":
		return "gif"
	case ".webp":
		return "webp"
	case ".bmp":
		return "bmp"
	case ".svg":
		return "svg"
	default:
		return ext
	}
}

func decodeExposureProgram(v int) string {
	switch v {
	case 0:
		return "Not defined"
	case 1:
		return "Manual"
	case 2:
		return "Normal program"
	case 3:
		return "Aperture priority"
	case 4:
		return "Shutter priority"
	case 5:
		return "Creative program"
	case 6:
		return "Action program"
	case 7:
		return "Portrait mode"
	case 8:
		return "Landscape mode"
	default:
		return ""
	}
}

func decodeMeteringMode(v int) string {
	switch v {
	case 0:
		return "Unknown"
	case 1:
		return "Average"
	case 2:
		return "Center-weighted average"
	case 3:
		return "Spot"
	case 4:
		return "Multi-spot"
	case 5:
		return "Pattern"
	case 6:
		return "Partial"
	default:
		return ""
	}
}

func decodeWhiteBalance(v int) string {
	switch v {
	case 0:
		return "Auto"
	case 1:
		return "Manual"
	default:
		return ""
	}
}

func decodeColorSpace(v int) string {
	switch v {
	case 1:
		return "sRGB"
	case 65535:
		return "Uncalibrated"
	default:
		return ""
	}
}

func decodeOrientation(v int) string {
	switch v {
	case 1:
		return "Normal"
	case 2:
		return "Mirrored horizontal"
	case 3:
		return "Rotated 180"
	case 4:
		return "Mirrored vertical"
	case 5:
		return "Mirrored horizontal & rotated 270"
	case 6:
		return "Rotated 90 CW"
	case 7:
		return "Mirrored horizontal & rotated 90"
	case 8:
		return "Rotated 270 CW"
	default:
		return ""
	}
}

func decodeResolutionUnit(v int) string {
	switch v {
	case 1:
		return "No unit"
	case 2:
		return "inches"
	case 3:
		return "centimeters"
	default:
		return ""
	}
}
