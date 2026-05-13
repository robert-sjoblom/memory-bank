package cli

import (
	"fmt"

	"github.com/robert-sjoblom/memory-bank/internal/config"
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
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fmt.Println(cfg.Identity.UserID)
	return nil
}
