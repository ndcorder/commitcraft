package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const marker = "# commitcraft"

const hookScript = `#!/bin/sh
# commitcraft
# This hook was installed by commitcraft. Do not edit.
commitcraft check --file "$1"
`

// Install writes the commit-msg hook into the repo's .git/hooks directory.
func Install(repoPath string, force bool) error {
	hooksDir := filepath.Join(repoPath, ".git", "hooks")
	if _, err := os.Stat(hooksDir); os.IsNotExist(err) {
		return fmt.Errorf("hooks directory not found: %s", hooksDir)
	}

	hookPath := filepath.Join(hooksDir, "commit-msg")

	if !force {
		if _, err := os.Stat(hookPath); err == nil {
			return fmt.Errorf("commit-msg hook already exists; use --force to overwrite")
		}
	}

	if err := os.WriteFile(hookPath, []byte(hookScript), 0755); err != nil {
		return fmt.Errorf("failed to write hook: %w", err)
	}

	return nil
}

// Uninstall removes the commit-msg hook if it was installed by commitcraft.
func Uninstall(repoPath string) error {
	hookPath := filepath.Join(repoPath, ".git", "hooks", "commit-msg")

	data, err := os.ReadFile(hookPath)
	if os.IsNotExist(err) {
		return nil // no-op
	}
	if err != nil {
		return fmt.Errorf("failed to read hook: %w", err)
	}

	if !strings.Contains(string(data), marker) {
		return fmt.Errorf("commit-msg hook was not installed by commitcraft; refusing to remove")
	}

	if err := os.Remove(hookPath); err != nil {
		return fmt.Errorf("failed to remove hook: %w", err)
	}

	return nil
}
