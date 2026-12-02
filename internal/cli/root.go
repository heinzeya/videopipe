package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "videopipe",
		Short: "Declarative video workflow engine",
		Long: `VideoPipe is an open-source workflow engine
for video processing, media automation, and AI pipelines.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}

	cmd.AddCommand(
		NewRunCmd(),
		NewValidateCmd(),
		NewInspectCmd(),
		NewProcessorsCmd(),
		NewVersionCmd(),
		NewProcessCmd(),
	)

	return cmd
}
