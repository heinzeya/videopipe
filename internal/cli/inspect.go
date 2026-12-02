package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func NewInspectCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <video>",
		Short: "Display video metadata",
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]

			info, err := os.Stat(path)
			if err != nil {
				return fmt.Errorf("access video: %w", err)
			}

			if info.IsDir() {
				return fmt.Errorf("video must be a file")
			}

			cmd.Printf("File: %s\n", path)
			cmd.Printf("Size: %.2f MB\n",
				float64(info.Size())/1_000_000,
			)

			return nil
		},
	}
}
