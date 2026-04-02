package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kexxt/commitcraft/internal/hooks"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove the commit-msg git hook",
	RunE:  runUninstall,
}

func runUninstall(cmd *cobra.Command, args []string) error {
	if err := hooks.Uninstall("."); err != nil {
		return err
	}
	fmt.Println("commit-msg hook removed successfully")
	return nil
}
