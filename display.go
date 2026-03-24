package main

import (
	"fmt"
	"strings"
)

const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorBlue   = "\033[34m"
	colorMagenta = "\033[35m"
)

func PrintHeader(targetURL string, imageCount int) {
	fmt.Println()
	fmt.Printf("%s%s  go-img-meta %s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s%s\n", colorDim, strings.Repeat("─", 70), colorReset)
	fmt.Printf("  URL:    %s%s%s\n", colorBlue, targetURL, colorReset)
	fmt.Printf("  Found:  %s%d images%s\n", colorGreen, imageCount, colorReset)
	fmt.Printf("%s%s%s\n\n", colorDim, strings.Repeat("─", 70), colorReset)
}

func PrintImageMeta(idx int, meta ImageMetadata) {
	fmt.Printf("%s%s┌─ [%d] %s%s\n", colorBold, colorYellow, idx+1, meta.Filename, colorReset)

	// ── Basic ──
	printSection("Basic Info")
	printField("URL", meta.URL)
	printField("File Type", meta.FileType)
	printField("Format", meta.Format)
	printField("Content-Type", meta.ContentType)
	printField("File Size", humanSize(meta.FileSize))
	if meta.Width > 0 && meta.Height > 0 {
		printField("Image Width", fmt.Sprintf("%d px", meta.Width))
		printField("Image Height", fmt.Sprintf("%d px", meta.Height))
	}

	// ── Image Structure (PNG IHDR) ──
	if meta.BitDepth > 0 {
		printSection("Image Structure")
		printField("Bit Depth", fmt.Sprintf("%d", meta.BitDepth))
		printField("Color Type", meta.ColorType)
		printField("Compression", meta.Compression)
		printField("Filter", meta.Filter)
		printField("Interlace", meta.Interlace)
	}

	// ── Physical Dimensions ──
	if meta.PixelsPerUnitX > 0 {
		printSection("Physical Dimensions")
		printField("Pixels Per Unit X", fmt.Sprintf("%d", meta.PixelsPerUnitX))
		printField("Pixels Per Unit Y", fmt.Sprintf("%d", meta.PixelsPerUnitY))
		printField("Pixel Units", meta.PixelUnits)
		if meta.DPIX > 0 {
			printField("DPI X", fmt.Sprintf("%.1f", meta.DPIX))
			printField("DPI Y", fmt.Sprintf("%.1f", meta.DPIY))
		}
	}

	// ── Color / Rendering ──
	if meta.Gamma > 0 || meta.SRGBIntent != "" || meta.ColorSpace != "" {
		printSection("Color & Rendering")
		if meta.Gamma > 0 {
			printField("Gamma", fmt.Sprintf("%.5f", meta.Gamma))
		}
		if meta.SRGBIntent != "" {
			printField("sRGB Intent", meta.SRGBIntent)
		}
		if meta.ColorSpace != "" {
			printField("Color Space", meta.ColorSpace)
		}
		if meta.Orientation != "" {
			printField("Orientation", meta.Orientation)
		}
	}

	// ── Resolution (EXIF) ──
	if meta.XResolution != "" {
		printSection("Resolution (EXIF)")
		printField("X Resolution", meta.XResolution)
		printField("Y Resolution", meta.YResolution)
		if meta.ResUnit != "" {
			printField("Resolution Unit", meta.ResUnit)
		}
	}

	// ── Camera ──
	if meta.CameraMake != "" || meta.CameraModel != "" {
		printSection("Camera")
		camera := strings.TrimSpace(meta.CameraMake + " " + meta.CameraModel)
		printField("Camera", camera)
		printField("Software", meta.Software)
	}

	// ── Dates ──
	if meta.DateOriginal != "" || meta.DateTime != "" {
		printSection("Dates")
		printField("Date Original", meta.DateOriginal)
		printField("Date/Time", meta.DateTime)
	}

	// ── Exposure ──
	if meta.ExposureTime != "" || meta.FNumber != "" || meta.ISO > 0 {
		printSection("Exposure")
		if meta.ExposureTime != "" {
			printField("Exposure Time", meta.ExposureTime+"s")
		}
		if meta.FNumber != "" {
			printField("Aperture", "f/"+meta.FNumber)
		}
		if meta.ISO > 0 {
			printField("ISO", fmt.Sprintf("%d", meta.ISO))
		}
		if meta.FocalLength != "" {
			printField("Focal Length", meta.FocalLength+"mm")
		}
		printField("Flash", meta.Flash)
		printField("Exposure Program", meta.ExposureProgram)
		printField("Metering Mode", meta.MeteringMode)
		printField("White Balance", meta.WhiteBalance)
	}

	// ── EXIF Pixel Dimensions ──
	if meta.PixelXDimension > 0 {
		printSection("EXIF Dimensions")
		printField("PixelXDimension", fmt.Sprintf("%d", meta.PixelXDimension))
		printField("PixelYDimension", fmt.Sprintf("%d", meta.PixelYDimension))
	}

	// ── User Comment ──
	if meta.UserComment != "" {
		printField("User Comment", meta.UserComment)
	}

	// ── GPS ──
	if meta.Latitude != nil && meta.Longitude != nil {
		printSection("GPS")
		printField("Latitude", fmt.Sprintf("%.6f", *meta.Latitude))
		printField("Longitude", fmt.Sprintf("%.6f", *meta.Longitude))
		if meta.Altitude != nil {
			printField("Altitude", fmt.Sprintf("%.1f m", *meta.Altitude))
		}
	}

	// ── Author / Copyright ──
	if meta.ImageDescription != "" || meta.Artist != "" || meta.Copyright != "" {
		printSection("Author / Copyright")
		printField("Description", meta.ImageDescription)
		printField("Artist", meta.Artist)
		printField("Copyright", meta.Copyright)
	}

	// ── ICC Profile ──
	if meta.ICCProfile != nil {
		icc := meta.ICCProfile
		printSection("ICC Profile")
		printField("Preferred CMM", icc.PreferredCMM)
		printField("Profile Version", icc.ProfileVersion)
		printField("Device Class", icc.DeviceClass)
		printField("Color Space", icc.ColorSpace)
		printField("Connection Space", icc.ConnectionSpace)
		printField("Profile Date", icc.ProfileDate)
		printField("ICC Signature", icc.ICCSignature)
		printField("Primary Platform", icc.PrimaryPlatform)
		printField("Device Manufacturer", icc.DeviceManufacturer)
		printField("Device Model", icc.DeviceModel)
		printField("Rendering Intent", icc.RenderingIntent)
		printField("Profile Creator", icc.ProfileCreator)
		printField("ICC Description", icc.Description)
		printField("ICC Copyright", icc.Copyright)
	}

	// ── PNG Text Chunks ──
	if len(meta.TextChunks) > 0 {
		printSection("PNG Text Chunks")
		for k, v := range meta.TextChunks {
			printField(k, v)
		}
	}

	fmt.Printf("%s%s└%s%s\n\n", colorBold, colorYellow, colorReset, colorDim+strings.Repeat("─", 69)+colorReset)
}

func PrintSummary(results []ImageMetadata, outputDir string) {
	totalSize := 0
	withExif := 0
	withGPS := 0
	withICC := 0
	for _, m := range results {
		totalSize += m.FileSize
		if len(m.RawEXIF) > 0 {
			withExif++
		}
		if m.Latitude != nil {
			withGPS++
		}
		if m.ICCProfile != nil {
			withICC++
		}
	}

	fmt.Printf("%s%s  Summary%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s%s\n", colorDim, strings.Repeat("─", 70), colorReset)
	fmt.Printf("  Total images:      %s%d%s\n", colorGreen, len(results), colorReset)
	fmt.Printf("  Total size:        %s%s%s\n", colorGreen, humanSize(totalSize), colorReset)
	fmt.Printf("  With EXIF data:    %s%d%s\n", colorGreen, withExif, colorReset)
	fmt.Printf("  With GPS data:     %s%d%s\n", colorGreen, withGPS, colorReset)
	fmt.Printf("  With ICC profile:  %s%d%s\n", colorGreen, withICC, colorReset)
	fmt.Printf("  Output dir:        %s%s%s\n", colorBlue, outputDir, colorReset)
	fmt.Printf("  JSON report:       %s%s/report.json%s\n", colorBlue, outputDir, colorReset)
	fmt.Printf("%s%s%s\n\n", colorDim, strings.Repeat("─", 70), colorReset)
}

func PrintError(imgURL string, err error) {
	fmt.Printf("  %s[SKIP]%s %s — %s\n", colorRed, colorReset, imgURL, err)
}

func printSection(title string) {
	fmt.Printf("  %s│%s  %s%s── %s ──%s\n", colorDim, colorReset, colorBold, colorMagenta, title, colorReset)
}

func printField(label, value string) {
	if value == "" {
		return
	}
	fmt.Printf("  %s│%s  %-22s %s\n", colorDim, colorReset, label+":", value)
}

func humanSize(bytes int) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	kb := float64(bytes) / 1024
	if kb < 1024 {
		return fmt.Sprintf("%.1f KB", kb)
	}
	mb := kb / 1024
	return fmt.Sprintf("%.2f MB", mb)
}
