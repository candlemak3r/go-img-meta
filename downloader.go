package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type DownloadedImage struct {
	URL      string
	FilePath string
	Data     []byte
	Error    error
}

var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

func sanitizeFilename(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "unknown"
	}
	name := filepath.Base(u.Path)
	if name == "" || name == "." || name == "/" {
		name = "image"
	}
	name = unsafeChars.ReplaceAllString(name, "_")
	if len(name) > 200 {
		name = name[:200]
	}
	return name
}

func DownloadImages(urls []string, outputDir string) []DownloadedImage {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return []DownloadedImage{{Error: fmt.Errorf("failed to create output dir: %w", err)}}
	}

	results := make([]DownloadedImage, len(urls))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10) // max 10 concurrent downloads

	// track filenames to avoid collisions
	usedNames := make(map[string]int)
	var mu sync.Mutex

	for i, imgURL := range urls {
		wg.Add(1)
		go func(idx int, u string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			results[idx] = downloadOne(u, outputDir, &mu, usedNames)
		}(i, imgURL)
	}

	wg.Wait()
	return results
}

func downloadOne(imgURL, outputDir string, mu *sync.Mutex, usedNames map[string]int) DownloadedImage {
	result := DownloadedImage{URL: imgURL}

	resp, err := httpGet(imgURL)
	if err != nil {
		result.Error = fmt.Errorf("download failed: %w", err)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Errorf("HTTP %d", resp.StatusCode)
		return result
	}

	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		result.Error = fmt.Errorf("not an image (Content-Type: %s)", ct)
		return result
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = fmt.Errorf("read failed: %w", err)
		return result
	}
	result.Data = data

	name := sanitizeFilename(imgURL)
	// add extension from content-type if missing
	if !hasImageExtension(name) {
		ext := extensionFromContentType(ct)
		name = name + ext
	}

	mu.Lock()
	usedNames[name]++
	count := usedNames[name]
	mu.Unlock()

	if count > 1 {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		name = fmt.Sprintf("%s_%d%s", base, count, ext)
	}

	result.FilePath = filepath.Join(outputDir, name)
	if err := os.WriteFile(result.FilePath, data, 0644); err != nil {
		result.Error = fmt.Errorf("save failed: %w", err)
		return result
	}

	return result
}

func hasImageExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".tiff", ".tif", ".svg", ".ico", ".avif":
		return true
	}
	return false
}

func extensionFromContentType(ct string) string {
	ct = strings.ToLower(strings.Split(ct, ";")[0])
	switch ct {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	case "image/tiff":
		return ".tiff"
	case "image/svg+xml":
		return ".svg"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return ".ico"
	case "image/avif":
		return ".avif"
	default:
		return ".img"
	}
}
