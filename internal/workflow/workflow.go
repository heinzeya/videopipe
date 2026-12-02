package workflow

type Workflow struct {
	Name  string `yaml:"name"`
	Input string `yaml:"input"`
	Steps []Step `yaml:"steps"`
}

type Step struct {
	ID    string         `yaml:"id"`
	Uses  string         `yaml:"uses"`
	Needs []string       `yaml:"needs,omitempty"`
	With  map[string]any `yaml:"with,omitempty"`
}
