package main

import (
	"net/url"
	"strings"
)

// Skill represents a skill item with a keyword and a specification/description.
type Skill struct {
	Keyword string `yaml:"keyword" json:"keyword"`
	Spec    string `yaml:"spec" json:"spec"`
}

type Resume struct {
	Logo     string `yaml:"logo" json:"logo"`
	LogoMime string `yaml:"logo_mime" json:"logo_mime"`
	Name     string `yaml:"name" json:"name"`
	Title    string `yaml:"title" json:"title"`
	Email    string `yaml:"email" json:"email"`
	Phone    string `yaml:"phone" json:"phone"`
	Website  string `yaml:"website" json:"website"`
	Location string `yaml:"location" json:"location"`
	// If true, show Experience and Projects as separate sections; if false, merge into one section
	SeparateWorkAndProjects bool     `yaml:"separate_work_and_projects" json:"separate_work_and_projects"`
	Summary                 string   `yaml:"summary" json:"summary"`
	SummaryBullets          []string `yaml:"summary_bullets" json:"summary_bullets"`
	Languages               []Skill  `yaml:"languages" json:"languages"`
	Skills                  []Skill  `yaml:"skills" json:"skills"`
	Experience              []struct {
		Company string   `yaml:"company" json:"company"`
		Role    string   `yaml:"role" json:"role"`
		Start   string   `yaml:"start" json:"start"`
		End     string   `yaml:"end" json:"end"`
		Bullets []string `yaml:"bullets" json:"bullets"`
	} `yaml:"experience" json:"experience"`
	Education []struct {
		School string `yaml:"school" json:"school"`
		Major  string `yaml:"major" json:"major"`
		Degree string `yaml:"degree" json:"degree"`
		Start  string `yaml:"start" json:"start"`
		End    string `yaml:"end" json:"end"`
	} `yaml:"education" json:"education"`
	Projects []struct {
		Name    string   `yaml:"name" json:"name"`
		Link    string   `yaml:"link" json:"link"`
		Start   string   `yaml:"start" json:"start"`
		End     string   `yaml:"end" json:"end"`
		Desc    string   `yaml:"desc" json:"desc"`
		Bullets []string `yaml:"bullets" json:"bullets"`
	} `yaml:"projects" json:"projects"`
	Addition []string `yaml:"addition" json:"addition"`
}

// Normalize empties for template rendering convenience.
func (r *Resume) Normalize() {
	if r == nil {
		return
	}
	if len(r.Skills) == 0 {
		r.Skills = nil
	}
	if len(r.Experience) == 0 {
		r.Experience = nil
	}
	if len(r.Projects) == 0 {
		r.Projects = nil
	}
	if len(r.Education) == 0 {
		r.Education = nil
	}
	if len(r.Addition) == 0 {
		r.Addition = nil
	}
	if len(r.Languages) == 0 {
		r.Languages = nil
	}
}

// Validate base fields and return warnings and errors.
func (r *Resume) Validate() (warnings []string, errs []string) {
	if strings.TrimSpace(r.Name) == "" {
		errs = append(errs, "Name is required.")
	}
	if strings.TrimSpace(r.Email) != "" {
		if !strings.Contains(r.Email, "@") || strings.Contains(r.Email, " ") {
			warnings = append(warnings, "Email looks invalid.")
		}
	}
	if strings.TrimSpace(r.Website) != "" {
		if u, err := url.Parse(r.Website); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			warnings = append(warnings, "Website must be a valid http(s) URL.")
		}
	}
	return warnings, errs
}
