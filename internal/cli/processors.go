package cli

import "github.com/spf13/cobra"

func NewProcessorsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "processors",
		Short: "List available processors",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("No processors registered yet.")
			return nil
		},
	}
}
