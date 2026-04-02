package changelog

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/kexxt/commitcraft/internal/parser"
	"github.com/kexxt/commitcraft/internal/types"
)

// Generate creates changelog content from git history between two refs.
func Generate(repoPath string, fromTag string, toRef string, cfg *types.Config) (string, error) {
	if toRef == "" {
		toRef = "HEAD"
	}

	var gitRange string
	if fromTag != "" {
		gitRange = fromTag + ".." + toRef
	} else {
		gitRange = toRef
	}

	entries, err := getCommitEntries(repoPath, gitRange)
	if err != nil {
		return "", err
	}

	return FormatChangelog(entries, "", time.Now().Format("2006-01-02"), cfg), nil
}

// FormatChangelog formats changelog entries into a markdown string.
// This is exported for testing without git.
func FormatChangelog(entries []types.ChangelogEntry, version string, date string, cfg *types.Config) string {
	if len(entries) == 0 {
		return ""
	}

	// Group entries by section
	sections := make(map[string][]types.ChangelogEntry)
	var breakingChanges []types.ChangelogEntry

	for _, entry := range entries {
		sectionName, ok := cfg.ChangelogSections[entry.Type]
		if !ok {
			continue
		}
		sections[sectionName] = append(sections[sectionName], entry)
		if entry.IsBreaking {
			breakingChanges = append(breakingChanges, entry)
		}
	}

	var sb strings.Builder

	// Version header
	if version != "" {
		sb.WriteString(fmt.Sprintf("## [%s] - %s\n", version, date))
	} else {
		sb.WriteString(fmt.Sprintf("## [Unreleased] - %s\n", date))
	}

	// Ordered section output based on default type order
	typeOrder := []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"}
	for _, t := range typeOrder {
		sectionName, ok := cfg.ChangelogSections[t]
		if !ok {
			continue
		}
		entries, ok := sections[sectionName]
		if !ok || len(entries) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("\n### %s\n\n", sectionName))
		for _, e := range entries {
			shortHash := e.Hash
			if len(shortHash) > 7 {
				shortHash = shortHash[:7]
			}
			if e.Scope != "" {
				sb.WriteString(fmt.Sprintf("- **%s**: %s (%s)\n", e.Scope, e.Description, shortHash))
			} else {
				sb.WriteString(fmt.Sprintf("- %s (%s)\n", e.Description, shortHash))
			}
		}
	}

	// Breaking changes section
	if len(breakingChanges) > 0 {
		sb.WriteString("\n### BREAKING CHANGES\n\n")
		for _, e := range breakingChanges {
			desc := e.BreakingDescription
			if desc == "" {
				desc = e.Description
			}
			sb.WriteString(fmt.Sprintf("- %s\n", desc))
		}
	}

	return sb.String()
}

func getCommitEntries(repoPath string, gitRange string) ([]types.ChangelogEntry, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--format=%H|%s|%ai", gitRange)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	var entries []types.ChangelogEntry
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 3 {
			continue
		}

		hash := parts[0]
		subject := parts[1]
		date := strings.Fields(parts[2])[0] // just the date part

		cm, err := parser.Parse(subject)
		if err != nil {
			continue // skip non-conventional commits
		}

		entry := types.ChangelogEntry{
			Type:        cm.Type,
			Scope:       cm.Scope,
			Description: cm.Description,
			Hash:        hash,
			Date:        date,
			IsBreaking:  cm.IsBreaking,
		}

		// Check footers for breaking change description
		for _, f := range cm.Footers {
			if f.Key == "BREAKING CHANGE" || f.Key == "BREAKING-CHANGE" {
				entry.BreakingDescription = f.Value
			}
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// GetLatestTag returns the most recent git tag.
func GetLatestTag(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "describe", "--tags", "--abbrev=0")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("no tags found: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// WriteChangelog writes changelog content to a file.
func WriteChangelog(content string, path string) error {
	return writeFile(path, content)
}

func writeFile(path string, content string) error {
	return exec.Command("sh", "-c", fmt.Sprintf("cat > %q <<'CCEOF'\n%sCCEOF", path, content)).Run()
}
