package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Print the current user_id.",
	Args:  cobra.NoArgs,
	RunE:  whoamiRun,
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}

func whoamiRun(cmd *cobra.Command, args []string) error {
	fmt.Println("user-id-goes-here")
	return nil
}
