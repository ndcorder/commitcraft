package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kexxt/commitcraft/internal/hooks"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the commit-msg git hook",
	RunE:  runInstall,
}

var installForce bool

func init() {
	installCmd.Flags().BoolVar(&installForce, "force", false, "overwrite existing hook")
}

func runInstall(cmd *cobra.Command, args []string) error {
	if err := hooks.Install(".", installForce); err != nil {
		return err
	}
	fmt.Println("commit-msg hook installed successfully")
	return nil
}
