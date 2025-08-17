package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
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
	if u, err := url.Parse(logoValue); err == nil && u.Scheme != "" {
		switch u.Scheme {
		case "http", "https", "file":
			return logoValue, warnings
		default:
			warnings = append(warnings, fmt.Sprintf("Unsupported logo URL scheme: %s", u.Scheme))
			return "", warnings
		}
	}
	// Treat as local file path
	if _, err := os.Stat(logoValue); err != nil {
		warnings = append(warnings, fmt.Sprintf("Logo file does not exist: %s", logoValue))
		return "", warnings
	}
	rel, err := filepath.Rel(outputDir, logoValue)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("Failed to compute relative path for logo: %v", err))
		return "", warnings
	}
	// Use forward slashes for HTML
	rel = filepath.ToSlash(rel)
	return rel, warnings
}

func validateResume(resume *Resume) (warnings []string, errs []string) {
	if strings.TrimSpace(resume.Name) == "" {
		errs = append(errs, "Name is required.")
	}
	if strings.TrimSpace(resume.Email) != "" {
		if !strings.Contains(resume.Email, "@") || strings.Contains(resume.Email, " ") {
			warnings = append(warnings, "Email looks invalid.")
		}
	}
	if strings.TrimSpace(resume.Website) != "" {
		if u, err := url.Parse(resume.Website); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			warnings = append(warnings, "Website must be a valid http(s) URL.")
		}
	}
	return warnings, errs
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

	// Validate base fields
	vWarns, vErrs := validateResume(resume)

	// Resolve logo to a standard URL or relative path; collect warnings
	// Note: compute against the absolute output directory for stable relative paths
	absOut, _ := filepath.Abs(outputPath)
	outDir := filepath.Dir(absOut)
	logoURL, lWarns := resolveLogoURL(resume.Logo, outDir)
	resume.Logo = logoURL
	vWarns = append(vWarns, lWarns...)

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
	if len(resume.Languages) == 0 {
		resume.Languages = nil
	}

	// Report validation messages
	for _, w := range vWarns {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}
	if len(vErrs) > 0 {
		for _, e := range vErrs {
			fmt.Fprintf(os.Stderr, "Error: %s\n", e)
		}
		os.Exit(1)
	}

	// Parse template with helpers
	funcs := template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s) },
	}
	tpl, err := template.New(filepath.Base(templatePath)).Funcs(funcs).ParseFiles(templatePath)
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
