package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

func loadResumeFromFile(inputPath string) (*Resume, error) {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	var resume Resume
	ext := filepath.Ext(inputPath)
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &resume); err != nil {
			return nil, fmt.Errorf("parse yaml: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &resume); err != nil {
			return nil, fmt.Errorf("parse json: %w", err)
		}
	default:
		// Try YAML first, then JSON
		if err := yaml.Unmarshal(data, &resume); err != nil {
			if err2 := json.Unmarshal(data, &resume); err2 != nil {
				return nil, errors.New("input is neither valid YAML nor JSON for Resume")
			}
		}
	}
	return &resume, nil
}

func ensureDir(dir string) error {
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

func normalizeLogo(logo string, logoMime string) string {
	if logo == "" {
		return logo
	}
	// already a data URL
	if strings.HasPrefix(logo, "data:") {
		return logo
	}
	// http/https URL
	if u, err := url.Parse(logo); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return logo
	}
	// local file path
	if data, err := os.ReadFile(logo); err == nil {
		mimeType := logoMime
		if mimeType == "" {
			if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(logo))); byExt != "" {
				mimeType = byExt
			} else {
				mimeType = http.DetectContentType(data)
			}
		}
		if mimeType == "" {
			mimeType = "image/png"
		}
		b64 := base64.StdEncoding.EncodeToString(data)
		return fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
	}
	// raw base64 payload
	if decoded, err := base64.StdEncoding.DecodeString(logo); err == nil {
		mimeType := logoMime
		if mimeType == "" {
			mimeType = http.DetectContentType(decoded)
			if mimeType == "application/octet-stream" || mimeType == "" {
				mimeType = "image/png"
			}
		}
		b64 := base64.StdEncoding.EncodeToString(decoded)
		return fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
	}
	// raw base64 without padding
	if decoded, err := base64.RawStdEncoding.DecodeString(logo); err == nil {
		mimeType := logoMime
		if mimeType == "" {
			mimeType = http.DetectContentType(decoded)
			if mimeType == "application/octet-stream" || mimeType == "" {
				mimeType = "image/png"
			}
		}
		b64 := base64.StdEncoding.EncodeToString(decoded)
		return fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
	}
	// Fallback: treat as URL even if no scheme
	return logo
}

func main() {
	var (
		inputPath    string
		templatePath string
		outputPath   string
	)

	flag.StringVar(&inputPath, "in", "", "Path to resume data file (.yaml|.yml|.json)")
	flag.StringVar(&templatePath, "tpl", "template/default.html", "Path to HTML template")
	flag.StringVar(&outputPath, "out", "target/resume.html", "Path to output HTML file")
	flag.Parse()

	if inputPath == "" {
		fmt.Fprintln(os.Stderr, "missing -in; provide a YAML/JSON resume file")
		flag.Usage()
		os.Exit(2)
	}

	resume, err := loadResumeFromFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load resume: %v\n", err)
		os.Exit(1)
	}

	// Normalize logo to data URL if needed
	if resume.Logo != "" {
		resume.Logo = normalizeLogo(resume.Logo, resume.LogoMime)
	}

	// Normalize empty collections to nil so template 'len' works cleanly
	if len(resume.Skills) == 0 {
		resume.Skills = nil
	}
	if len(resume.Experience) == 0 {
		resume.Experience = nil
	}
	if len(resume.Projects) == 0 {
		resume.Projects = nil
	}
	if len(resume.Education) == 0 {
		resume.Education = nil
	}
	if len(resume.Addition) == 0 {
		resume.Addition = nil
	}

	// Parse template
	tpl, err := template.New(filepath.Base(templatePath)).ParseFiles(templatePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse template: %v\n", err)
		os.Exit(1)
	}

	// Ensure output dir exists
	if err := ensureDir(filepath.Dir(outputPath)); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create output dir: %v\n", err)
		os.Exit(1)
	}

	f, err := os.Create(outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create output: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := tpl.Execute(f, resume); err != nil {
		fmt.Fprintf(os.Stderr, "failed to render template: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("wrote %s\n", outputPath)
}
