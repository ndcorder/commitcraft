package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kexxt/commitcraft/internal/config"
	"github.com/kexxt/commitcraft/internal/validator"
)

var checkCmd = &cobra.Command{
	Use:   "check [message]",
	Short: "Validate a commit message",
	Long:  "Validate a commit message against Conventional Commits and your project's configuration.",
	RunE:  runCheck,
}

var (
	checkFile string
	checkJSON bool
)

func init() {
	checkCmd.Flags().StringVar(&checkFile, "file", "", "read commit message from file")
	checkCmd.Flags().BoolVar(&checkJSON, "json", false, "output errors as JSON")
}

func runCheck(cmd *cobra.Command, args []string) error {
	var message string

	switch {
	case len(args) > 0:
		message = args[0]
	case checkFile != "":
		data, err := os.ReadFile(checkFile)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		message = string(data)
	default:
		// Read from stdin
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("failed to read stdin: %w", err)
		}
		message = string(data)
	}

	message = strings.TrimSpace(message)
	if message == "" {
		return fmt.Errorf("no commit message provided")
	}

	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	errs := validator.Validate(message, cfg)

	if len(errs) == 0 {
		if !checkJSON {
			fmt.Println("Commit message is valid")
		} else {
			fmt.Println("[]")
		}
		return nil
	}

	if checkJSON {
		data, _ := json.MarshalIndent(errs, "", "  ")
		fmt.Println(string(data))
	} else {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "error: %s\n", e.Message)
		}
	}

	os.Exit(1)
	return nil
}
