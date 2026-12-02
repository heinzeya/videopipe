package workflow

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		steps   []Step
		wantErr bool
	}{
		{
			name: "valid workflow",
			steps: []Step{
				{
					ID:   "a",
					Uses: "video/inspect",
				},
				{
					ID:    "b",
					Uses:  "video/compress",
					Needs: []string{"a"},
				},
			},
		},
		{
			name:    "empty steps",
			steps:   nil,
			wantErr: true,
		},
		{
			name: "duplicate IDs",
			steps: []Step{
				{ID: "a", Uses: "video/inspect"},
				{ID: "a", Uses: "video/compress"},
			},
			wantErr: true,
		},
		{
			name: "unknown dependency",
			steps: []Step{
				{
					ID:    "a",
					Uses:  "video/compress",
					Needs: []string{"missing"},
				},
			},
			wantErr: true,
		},
		{
			name: "circular dependency",
			steps: []Step{
				{
					ID:    "a",
					Uses:  "video/inspect",
					Needs: []string{"b"},
				},
				{
					ID:    "b",
					Uses:  "video/compress",
					Needs: []string{"a"},
				},
			},
			wantErr: true,
		},
		{
			name: "self dependency",
			steps: []Step{
				{
					ID:    "a",
					Uses:  "video/compress",
					Needs: []string{"a"},
				},
			},
			wantErr: true,
		},
		{
			name: "negative retries",
			steps: []Step{
				{
					ID:      "a",
					Uses:    "video/compress",
					Retries: -1,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf := &Workflow{
				Name:  "test",
				Input: "video.mp4",
				Steps: tt.steps,
			}

			err := Validate(wf)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"Validate() error = %v, wantErr = %t",
					err,
					tt.wantErr,
				)
			}
		})
	}
}
