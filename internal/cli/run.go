package cli

import (
	"fmt"

	"github.com/heinzeya/videopipe/internal/workflow"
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
		return fmt.Errorf(
			"workers must be greater than zero",
		)
	}

	wf, err := workflow.Load(path)
	if err != nil {
		return err
	}

	if err := workflow.Validate(wf); err != nil {
		return fmt.Errorf(
			"validation failed: %w", err,
		)
	}

	dag, err := workflow.BuildDAG(wf)
	if err != nil {
		return err
	}

	if err := cmd.Context().Err(); err != nil {
		return err
	}

	if opts.DryRun {
		return printExecutionPlan(cmd, wf, dag, opts)
	}

	// Integrate the execution engine here.
	return fmt.Errorf(
		"workflow engine not implemented yet",
	)
}

func printExecutionPlan(
	cmd *cobra.Command,
	wf *workflow.Workflow,
	dag *workflow.DAG,
	opts *RunOptions,
) error {
	levels, err := dag.ExecutionLevels()
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()

	fmt.Fprintf(out, "Workflow: %s\n", wf.Name)
	fmt.Fprintf(out, "Input:    %s\n", wf.Input)
	fmt.Fprintf(out, "Workers:  %d\n", opts.Workers)
	fmt.Fprintf(out, "Output:   %s\n", opts.Output)
	fmt.Fprintf(out, "Steps:    %d\n", len(wf.Steps))

	fmt.Fprintln(out, "\nExecution plan:")

	for i, level := range levels {
		fmt.Fprintf(out, "\nLevel %d\n", i+1)

		for _, id := range level {
			step := dag.Steps[id]

			fmt.Fprintf(
				out,
				"  - %-15s %s\n",
				step.ID,
				step.Uses,
			)

			if opts.Verbose {
				fmt.Fprintf(
					out,
					"    Dependencies: %v\n",
					step.Needs,
				)
			}
		}
	}

	fmt.Fprintln(
		out,
		"\nDry run completed. No tasks executed.",
	)

	return nil
}
