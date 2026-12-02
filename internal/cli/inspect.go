package cli

import (
	"encoding/json"
	"github.com/heinzeya/videopipe/internal/ffmpeg"
	"github.com/spf13/cobra"
)

func NewInspectCmd() *cobra.Command {
	return &cobra.Command{
		Use: "inspect <video>", Short: "Display video metadata", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			metadata, err := (ffmpeg.Runner{}).Probe(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(metadata)
		},
	}
}
