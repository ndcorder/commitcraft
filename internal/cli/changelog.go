package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/kexxt/commitcraft/internal/changelog"
	"github.com/kexxt/commitcraft/internal/config"
)

var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Generate a changelog from git history",
	RunE:  runChangelog,
}

var (
	changelogFrom       string
	changelogTo         string
	changelogUnreleased bool
	changelogOutput     string
)

func init() {
	changelogCmd.Flags().StringVar(&changelogFrom, "from", "", "start tag")
	changelogCmd.Flags().StringVar(&changelogTo, "to", "HEAD", "end ref")
	changelogCmd.Flags().BoolVar(&changelogUnreleased, "unreleased", false, "include unreleased changes")
	changelogCmd.Flags().StringVar(&changelogOutput, "output", "", "output file path")
}

func runChangelog(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fromTag := changelogFrom
	if fromTag == "" && !changelogUnreleased {
		tag, err := changelog.GetLatestTag(".")
		if err != nil {
			fromTag = ""
		} else {
			fromTag = tag
		}
	}

	content, err := changelog.Generate(".", fromTag, changelogTo, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate changelog: %w", err)
	}

	if changelogOutput != "" {
		if err := os.WriteFile(changelogOutput, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write changelog: %w", err)
		}
		fmt.Printf("Changelog written to %s\n", changelogOutput)
	} else {
		fmt.Print(content)
	}

	return nil
}
