package workflow

type Workflow struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	Version     string `yaml:"version,omitempty"`
	Input       string `yaml:"input"`
	Steps       []Step `yaml:"steps"`
}
