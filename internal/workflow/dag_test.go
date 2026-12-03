package workflow

import "testing"

func TestInvalidGraphs(t *testing.T) {
	for _, steps := range [][]Step{{{ID: "a", Uses: "x", Needs: []string{"b"}}, {ID: "b", Uses: "x", Needs: []string{"a"}}}, {{ID: "a", Uses: "x", Needs: []string{"missing"}}}, {{ID: "a", Uses: "x", Source: "other.video"}}, {{ID: "../a", Uses: "x"}}} {
		if err := Validate(&Workflow{Name: "w", Input: "in", Steps: steps}); err == nil {
			t.Fatalf("accepted invalid graph: %v", steps)
		}
	}
}
