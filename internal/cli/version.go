package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kexxt/commitcraft/internal/config"
	"github.com/kexxt/commitcraft/internal/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Suggest a semantic version bump based on commits",
	RunE:  runVersion,
}

var (
	versionCurrent string
	versionJSON    bool
)

func init() {
	versionCmd.Flags().StringVar(&versionCurrent, "current", "", "current version (auto-detected if omitted)")
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "output as JSON")
}

func runVersion(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	current, next, bump, err := version.SuggestBump(".", versionCurrent, cfg)
	if err != nil {
		return err
	}

	if versionJSON {
		result := map[string]string{
			"current": current,
			"next":    next,
			"bump":    bump.String(),
		}
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
	} else {
		fmt.Printf("Current version: %s\n", current)
		fmt.Printf("Suggested bump:  %s\n", bump)
		fmt.Printf("Next version:    %s\n", next)
	}

	return nil
}
