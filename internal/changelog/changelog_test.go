package changelog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kexxt/commitcraft/internal/types"
)

func defaultCfg() *types.Config {
	return types.DefaultConfig()
}

func TestFormatChangelogGroupsByType(t *testing.T) {
	entries := []types.ChangelogEntry{
		{Type: "feat", Scope: "api", Description: "add user endpoint", Hash: "abc1234def", Date: "2024-01-15"},
		{Type: "fix", Scope: "", Description: "resolve crash on startup", Hash: "def5678abc", Date: "2024-01-14"},
		{Type: "feat", Scope: "", Description: "add dashboard", Hash: "ghi9012def", Date: "2024-01-13"},
	}

	result := FormatChangelog(entries, "0.2.0", "2024-01-15", defaultCfg())

	assert.Contains(t, result, "## [0.2.0] - 2024-01-15")
	assert.Contains(t, result, "### Features")
	assert.Contains(t, result, "### Bug Fixes")
	assert.Contains(t, result, "**api**: add user endpoint (abc1234)")
	assert.Contains(t, result, "resolve crash on startup (def5678)")
	assert.Contains(t, result, "add dashboard (ghi9012)")
}

func TestFormatChangelogBreakingChanges(t *testing.T) {
	entries := []types.ChangelogEntry{
		{Type: "feat", Description: "new api", Hash: "abc1234def", IsBreaking: true, BreakingDescription: "removed old API"},
	}

	result := FormatChangelog(entries, "1.0.0", "2024-01-15", defaultCfg())

	assert.Contains(t, result, "### BREAKING CHANGES")
	assert.Contains(t, result, "removed old API")
}

func TestFormatChangelogEmptyEntries(t *testing.T) {
	result := FormatChangelog(nil, "1.0.0", "2024-01-15", defaultCfg())
	assert.Equal(t, "", result)
}

func TestFormatChangelogHashAbbreviation(t *testing.T) {
	entries := []types.ChangelogEntry{
		{Type: "fix", Description: "fix bug", Hash: "abcdef1234567890", Date: "2024-01-15"},
	}

	result := FormatChangelog(entries, "0.1.1", "2024-01-15", defaultCfg())
	assert.Contains(t, result, "(abcdef1)")
	assert.NotContains(t, result, "abcdef1234567890")
}

func TestFormatChangelogOmitsEmptySections(t *testing.T) {
	entries := []types.ChangelogEntry{
		{Type: "feat", Description: "add feature", Hash: "abc1234", Date: "2024-01-15"},
	}

	result := FormatChangelog(entries, "0.2.0", "2024-01-15", defaultCfg())
	assert.Contains(t, result, "### Features")
	assert.NotContains(t, result, "### Bug Fixes")
}

func TestFormatChangelogUnreleased(t *testing.T) {
	entries := []types.ChangelogEntry{
		{Type: "feat", Description: "add thing", Hash: "abc1234", Date: "2024-01-15"},
	}

	result := FormatChangelog(entries, "", "2024-01-15", defaultCfg())
	assert.True(t, strings.HasPrefix(result, "## [Unreleased]"))
}
