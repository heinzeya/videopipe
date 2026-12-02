package cli

import (
	"runtime"

	"github.com/spf13/cobra"
)

var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Display VideoPipe version information",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Printf("VideoPipe:  %s\n", Version)
			cmd.Printf("Commit:     %s\n", Commit)
			cmd.Printf("Build date: %s\n", BuildDate)
			cmd.Printf("Go version: %s\n", runtime.Version())
			cmd.Printf("Platform:   %s/%s\n",
				runtime.GOOS,
				runtime.GOARCH,
			)

			return nil
		},
	}
}
