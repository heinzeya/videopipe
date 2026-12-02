package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func NewValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "validate <workflow.yaml>",
		Short:   "Validate a workflow configuration",
		Aliases: []string{"check"},
		Args:    cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]

			info, err := os.Stat(path)
			if err != nil {
				return fmt.Errorf("access workflow: %w", err)
			}

			if info.IsDir() {
				return fmt.Errorf("workflow must be a file")
			}

			cmd.Printf("Workflow file found: %s\n", path)

			return fmt.Errorf(
				"YAML validation not implemented yet",
			)
		},
	}
}
