package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
