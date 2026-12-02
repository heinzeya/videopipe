package cli

import (
	"fmt"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor"
	"github.com/spf13/cobra"
)

func NewProcessorsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "processors", Short: "List registered processors", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, name := range processor.Builtin(ffmpeg.Runner{}).Names() {
				fmt.Fprintln(cmd.OutOrStdout(), name)
			}
			return nil
		},
	}
}
