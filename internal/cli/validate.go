package cli

import (
	"fmt"

	"github.com/heinzeya/videopipe/internal/workflow"
	"github.com/spf13/cobra"
)

func NewValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "validate <workflow.yaml>",
		Short:   "Validate a workflow configuration",
		Aliases: []string{"check"},
		Args:    cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			wf, err := workflow.Load(args[0])
			if err != nil {
				return err
			}

			if err := workflow.Validate(wf); err != nil {
				return fmt.Errorf(
					"validation failed: %w", err,
				)
			}

			fmt.Fprintln(
				cmd.OutOrStdout(),
				"Workflow is valid.",
			)

			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Name:  %s\nInput: %s\nSteps: %d\n",
				wf.Name,
				wf.Input,
				len(wf.Steps),
			)

			return nil
		},
	}
}
