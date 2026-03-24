package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Report struct {
	URL        string          `json:"url"`
	ScrapedAt  string          `json:"scraped_at"`
	TotalFound int             `json:"total_found"`
	TotalSize  int             `json:"total_size_bytes"`
	Images     []ImageMetadata `json:"images"`
}

func WriteReport(targetURL string, metadata []ImageMetadata, outputDir string) error {
	totalSize := 0
	for _, m := range metadata {
		totalSize += m.FileSize
	}

	report := Report{
		URL:        targetURL,
		ScrapedAt:  time.Now().UTC().Format(time.RFC3339),
		TotalFound: len(metadata),
		TotalSize:  totalSize,
		Images:     metadata,
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	outPath := filepath.Join(outputDir, "report.json")
	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}
