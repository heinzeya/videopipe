package workflow

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	content := `
name: test-workflow
input: video.mp4

steps:
  - id: compress
    uses: video/compress
    with:
      crf: 23
`

	wf, err := Parse(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	if wf.Name != "test-workflow" {
		t.Fatalf("unexpected name: %s", wf.Name)
	}

	if len(wf.Steps) != 1 {
		t.Fatalf(
			"expected 1 step, got %d",
			len(wf.Steps),
		)
	}

	if wf.Steps[0].Uses != "video/compress" {
		t.Fatal("unexpected processor")
	}
}

func TestParseUnknownField(t *testing.T) {
	content := `
name: test
input: video.mp4
steps:
  - id: compress
    use: video/compress
`

	_, err := Parse(strings.NewReader(content))

	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestParseInvalidYAML(t *testing.T) {
	content := `steps: [invalid`

	_, err := Parse(strings.NewReader(content))

	if err == nil {
		t.Fatal("expected YAML parsing error")
	}
}

func TestParseMultipleDocuments(t *testing.T) {
	content := `
name: first
---
name: second
`

	_, err := Parse(strings.NewReader(content))

	if err == nil {
		t.Fatal("expected multiple documents error")
	}
}
