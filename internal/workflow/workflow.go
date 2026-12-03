package workflow

type Workflow struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Version     string `yaml:"version,omitempty"`
	Input       string `yaml:"input"`
	Steps       []Step `yaml:"steps"`
}
type Step struct {
	ID      string         `yaml:"id"`
	Name    string         `yaml:"name,omitempty"`
	Uses    string         `yaml:"uses"`
	Needs   []string       `yaml:"needs,omitempty"`
	With    map[string]any `yaml:"with,omitempty"`
	Retries int            `yaml:"retries,omitempty"`
	Source  string         `yaml:"source,omitempty"`
}
