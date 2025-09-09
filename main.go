package main

import (
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
)

// helper functions moved to io.go and validate.go

func main() {
	var (
		inputPath    string
		templatePath string
		outputPath   string
		anonymize    bool
	)

	flag.StringVar(&inputPath, "in", "", "Path to resume data file (.yaml|.yml|.json)")
	flag.StringVar(&templatePath, "tpl", "template/default.html", "Path to HTML template")
	flag.StringVar(&outputPath, "out", "target/resume.html", "Path to output HTML file")
	flag.BoolVar(&anonymize, "anon", false, "Generate anonymized resume (mask personal info, anonymize companies and links, randomize dates)")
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

	// Optionally anonymize before validations and URL normalization
	if anonymize {
		anonymizeResume(resume)
	}

	// Validate base fields
	vWarns, vErrs := resume.Validate()

	// Resolve logo to a standard URL or relative path; collect warnings
	// Note: compute against the absolute output directory for stable relative paths
	absOut, _ := filepath.Abs(outputPath)
	outDir := filepath.Dir(absOut)
	logoURL, lWarns := resolveLogoURL(resume.Logo, outDir)
	resume.Logo = logoURL
	vWarns = append(vWarns, lWarns...)

	// Normalize collections
	resume.Normalize()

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
