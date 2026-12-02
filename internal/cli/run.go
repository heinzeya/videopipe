package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type RunOptions struct {
	Workers int
	Output  string
	DryRun  bool
	Verbose bool
}

func NewRunCmd() *cobra.Command {
	opts := &RunOptions{}

	cmd := &cobra.Command{
		Use:   "run <workflow.yaml>",
		Short: "Execute a video processing workflow",
		Args:  cobra.ExactArgs(1),

		Example: `  videopipe run workflow.yaml
  videopipe run workflow.yaml --workers 4
  videopipe run workflow.yaml --dry-run`,

		RunE: func(cmd *cobra.Command, args []string) error {
			return runWorkflow(cmd, args[0], opts)
		},
	}

	cmd.Flags().IntVarP(
		&opts.Workers,
		"workers", "w", 4,
		"Maximum number of concurrent workers",
	)

	cmd.Flags().StringVarP(
		&opts.Output,
		"output", "o", "./output",
		"Output directory",
	)

	cmd.Flags().BoolVar(
		&opts.DryRun,
		"dry-run", false,
		"Preview workflow without executing",
	)

	cmd.Flags().BoolVarP(
		&opts.Verbose,
		"verbose", "v", false,
		"Enable verbose output",
	)

	return cmd
}

func runWorkflow(
	cmd *cobra.Command,
	path string,
	opts *RunOptions,
) error {

	if opts.Workers < 1 {
		return fmt.Errorf("workers must be greater than zero")
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("access workflow: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("workflow must be a file")
	}

	if err := cmd.Context().Err(); err != nil {
		return err
	}

	cmd.Printf("Workflow: %s\n", path)
	cmd.Printf("Workers:  %d\n", opts.Workers)
	cmd.Printf("Output:   %s\n", opts.Output)
	cmd.Printf("Dry run:  %t\n", opts.DryRun)
	cmd.Printf("Verbose:  %t\n", opts.Verbose)

	return fmt.Errorf("workflow engine not implemented yet")
}
