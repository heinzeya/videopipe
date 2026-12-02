package workflow

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Workflow, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf(
			"open workflow %q: %w", path, err,
		)
	}

	defer file.Close()

	return Parse(file)
}

func Parse(reader io.Reader) (*Workflow, error) {
	var wf Workflow

	decoder := yaml.NewDecoder(reader)
	decoder.KnownFields(true)

	if err := decoder.Decode(&wf); err != nil {
		return nil, fmt.Errorf(
			"parse workflow: %w", err,
		)
	}

	// Reject additional YAML documents.
	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf(
				"parse workflow: %w", err,
			)
		}

		return nil, fmt.Errorf(
			"workflow must contain a single YAML document",
		)
	}

	return &wf, nil
}
