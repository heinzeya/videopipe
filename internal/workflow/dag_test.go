package workflow

import (
	"reflect"
	"testing"
)

func TestExecutionLevels(t *testing.T) {
	wf := &Workflow{
		Steps: []Step{
			{ID: "inspect"},
			{
				ID:    "compress",
				Needs: []string{"inspect"},
			},
			{
				ID:    "thumbnail",
				Needs: []string{"inspect"},
			},
			{
				ID:    "audio",
				Needs: []string{"inspect"},
			},
			{
				ID:    "hls",
				Needs: []string{"compress"},
			},
		},
	}

	dag, err := BuildDAG(wf)
	if err != nil {
		t.Fatal(err)
	}

	got, err := dag.ExecutionLevels()
	if err != nil {
		t.Fatal(err)
	}

	want := [][]string{
		{"inspect"},
		{"compress", "thumbnail", "audio"},
		{"hls"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTopologicalSort(t *testing.T) {
	wf := &Workflow{
		Steps: []Step{
			{ID: "a"},
			{ID: "b", Needs: []string{"a"}},
			{ID: "c", Needs: []string{"b"}},
		},
	}

	dag, err := BuildDAG(wf)
	if err != nil {
		t.Fatal(err)
	}

	// Verify sorting can run repeatedly.
	for i := 0; i < 2; i++ {
		got, err := dag.TopologicalSort()
		if err != nil {
			t.Fatal(err)
		}

		want := []string{"a", "b", "c"}

		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCircularDependency(t *testing.T) {
	wf := &Workflow{
		Steps: []Step{
			{ID: "a", Needs: []string{"c"}},
			{ID: "b", Needs: []string{"a"}},
			{ID: "c", Needs: []string{"b"}},
		},
	}

	_, err := BuildDAG(wf)

	if err == nil {
		t.Fatal("expected circular dependency error")
	}
}
