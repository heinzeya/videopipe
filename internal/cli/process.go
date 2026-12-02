package cli

import (
	"encoding/json"
	"fmt"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/heinzeya/videopipe/internal/processor"
	"github.com/heinzeya/videopipe/pkg/plugin"
	"github.com/spf13/cobra"
)

func NewProcessCmd() *cobra.Command {
	var output, raw string
	cmd := &cobra.Command{
		Use: "process <processor> <video>", Short: "Execute one processor", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, ok := processor.Builtin(ffmpeg.Runner{}).Get(args[0])
			if !ok {
				return fmt.Errorf("unknown processor %q", args[0])
			}
			var params map[string]any
			if err := json.Unmarshal([]byte(raw), &params); err != nil {
				return err
			}
			result, err := p.Execute(cmd.Context(), plugin.Input{Source: args[1], Workspace: output}, params)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(result)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "./output", "Output directory (use a fresh directory for each run)")
	cmd.Flags().StringVar(&raw, "params", "{}", "Processor parameters as JSON")
	return cmd
}
