package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var unsafeDirChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

func main() {
	outputDir := flag.String("o", "img-meta-output", "base output directory")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: go-img-meta [flags] <url> [url2] [url3] ...\n\nScrape images from one or more URLs, extract metadata, and generate reports.\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n  go-img-meta https://example.com\n  go-img-meta https://site1.com https://site2.com\n  go-img-meta -o ./results https://example.com\n")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	urls := flag.Args()

	for i, targetURL := range urls {
		if i > 0 {
			fmt.Printf("\n%s%s%s\n", colorDim, strings.Repeat("═", 70), colorReset)
		}
		processURL(targetURL, *outputDir, len(urls) > 1)
	}
}

func processURL(targetURL, baseDir string, multiSite bool) {
	// 1. Scrape image URLs
	fmt.Printf("\n%s  Fetching %s ...%s\n", colorDim, targetURL, colorReset)
	imageURLs, err := FetchAndParseImages(targetURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError:%s %v\n", colorRed, colorReset, err)
		return
	}

	if len(imageURLs) == 0 {
		fmt.Printf("%sNo images found on the page.%s\n", colorYellow, colorReset)
		return
	}

	PrintHeader(targetURL, len(imageURLs))

	// Build per-site output directory
	siteDir := filepath.Join(baseDir, siteDirName(targetURL))

	// 2. Download images
	fmt.Printf("%s  Downloading %d images...%s\n", colorDim, len(imageURLs), colorReset)
	fmt.Printf("%s  Output: %s%s\n\n", colorDim, siteDir, colorReset)
	downloaded := DownloadImages(imageURLs, siteDir)

	// 3. Extract metadata and display
	var allMeta []ImageMetadata
	idx := 0
	for _, img := range downloaded {
		if img.Error != nil {
			PrintError(img.URL, img.Error)
			continue
		}
		meta := ExtractMetadata(img)
		allMeta = append(allMeta, meta)
		PrintImageMeta(idx, meta)
		idx++
	}

	// 4. Write JSON report
	if len(allMeta) > 0 {
		if err := WriteReport(targetURL, allMeta, siteDir); err != nil {
			fmt.Fprintf(os.Stderr, "%sError writing report:%s %v\n", colorRed, colorReset, err)
			return
		}
	}

	// 5. Summary
	PrintSummary(allMeta, siteDir)
}

// siteDirName turns a URL into a clean directory name like "en.wikipedia.org_wiki_Cats"
func siteDirName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "unknown"
	}

	host := u.Hostname()
	// Strip www. prefix
	host = strings.TrimPrefix(host, "www.")

	path := strings.Trim(u.Path, "/")
	path = strings.ReplaceAll(path, "/", "_")

	name := host
	if path != "" {
		name = host + "_" + path
	}

	name = unsafeDirChars.ReplaceAllString(name, "_")

	// Collapse multiple underscores
	for strings.Contains(name, "__") {
		name = strings.ReplaceAll(name, "__", "_")
	}
	name = strings.Trim(name, "_")

	if len(name) > 120 {
		name = name[:120]
	}

	return name
}
