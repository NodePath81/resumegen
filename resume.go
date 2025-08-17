package main

// Skill represents a skill item with a keyword and a specification/description.
type Skill struct {
	Keyword string `yaml:"keyword" json:"keyword"`
	Spec    string `yaml:"spec" json:"spec"`
}

type Resume struct {
	Logo       string  `yaml:"logo" json:"logo"`
	LogoMime   string  `yaml:"logo_mime" json:"logo_mime"`
	Name       string  `yaml:"name" json:"name"`
	Title      string  `yaml:"title" json:"title"`
	Email      string  `yaml:"email" json:"email"`
	Phone      string  `yaml:"phone" json:"phone"`
	Website    string  `yaml:"website" json:"website"`
	Location   string  `yaml:"location" json:"location"`
	Summary    string  `yaml:"summary" json:"summary"`
	Languages  []Skill `yaml:"languages" json:"languages"`
	Skills     []Skill `yaml:"skills" json:"skills"`
	Experience []struct {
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
