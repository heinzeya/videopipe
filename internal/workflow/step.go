package workflow

type Step struct {
	ID      string         `yaml:"id"`
	Name    string         `yaml:"name,omitempty"`
	Uses    string         `yaml:"uses"`
	Needs   []string       `yaml:"needs,omitempty"`
	With    map[string]any `yaml:"with,omitempty"`
	Retries int            `yaml:"retries,omitempty"`
}
