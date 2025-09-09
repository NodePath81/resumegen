package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// resolveLogoURL converts a provided logo value into a URL suitable for HTML <img src>.
// Supported inputs:
// - http/https/file URL: returned as-is
// - local filesystem path: returned as a relative path from the output directory
// - empty: returned empty
// Data URIs are not supported and will be warned and ignored.
func resolveLogoURL(logoValue string, outputDir string) (string, []string) {
	var warnings []string
	if logoValue == "" {
		return "", warnings
	}
	if strings.HasPrefix(logoValue, "data:") {
		warnings = append(warnings, "Logo data URI is not supported anymore. Please provide an http(s) URL or a local file path.")
		return "", warnings
	}
	// URL scheme validation moved into Resume.Validate; here we just compute relative paths when needed
	// Treat as local file path
	// Note: filesystem checks are intentionally deferred to caller if needed
	rel, err := filepath.Rel(outputDir, logoValue)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("Failed to compute relative path for logo: %v", err))
		return "", warnings
	}
	// Use forward slashes for HTML
	rel = filepath.ToSlash(rel)
	return rel, warnings
}

// validation moved to Resume.Validate in resume.go
