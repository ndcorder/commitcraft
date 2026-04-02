package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kexxt/commitcraft/internal/types"
)

var (
	headerRegex = regexp.MustCompile(`^(\w+)(\(([^)]+)\))?(!)?\:\s*(.+)$`)
	footerRegex = regexp.MustCompile(`^([\w-]+|BREAKING CHANGE)(: | #)(.+)$`)
)

// Parse parses a raw commit message string into a CommitMessage.
func Parse(message string) (*types.CommitMessage, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return nil, fmt.Errorf("empty commit message")
	}

	lines := strings.Split(message, "\n")
	header := lines[0]

	matches := headerRegex.FindStringSubmatch(header)
	if matches == nil {
		return nil, fmt.Errorf("commit message header does not match Conventional Commits format: %s", header)
	}

	cm := &types.CommitMessage{
		Type:        matches[1],
		Scope:       matches[3],
		Description: matches[5],
		IsBreaking:  matches[4] == "!",
	}

	if len(lines) > 1 {
		parseBodyAndFooters(lines[1:], cm)
	}

	return cm, nil
}

func parseBodyAndFooters(lines []string, cm *types.CommitMessage) {
	// Find where footers start by scanning from the end
	footerStart := findFooterStart(lines)

	// Everything between header and footers is the body
	if footerStart > 0 {
		bodyLines := lines[:footerStart]
		body := strings.TrimSpace(strings.Join(bodyLines, "\n"))
		cm.Body = body
	} else if footerStart == -1 {
		// No footers found, everything is body
		body := strings.TrimSpace(strings.Join(lines, "\n"))
		cm.Body = body
		return
	}

	// Parse footers
	if footerStart >= 0 {
		parseFooters(lines[footerStart:], cm)
	}
}

func findFooterStart(lines []string) int {
	// Footers must be preceded by a blank line and form a contiguous block at the end.
	// Scan backwards to find the last blank line, then check if everything after it is footers.
	lastBlank := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			lastBlank = i
			break
		}
	}

	if lastBlank == -1 {
		return -1
	}

	// Check if the block after the last blank line starts with a footer
	afterBlank := lines[lastBlank+1:]
	if len(afterBlank) == 0 {
		return -1
	}

	if footerRegex.MatchString(afterBlank[0]) {
		return lastBlank + 1
	}

	return -1
}

func parseFooters(lines []string, cm *types.CommitMessage) {
	var currentFooter *types.Footer

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		matches := footerRegex.FindStringSubmatch(line)
		if matches != nil {
			if currentFooter != nil {
				cm.Footers = append(cm.Footers, *currentFooter)
			}
			currentFooter = &types.Footer{
				Key:   matches[1],
				Value: matches[3],
			}

			if matches[1] == "BREAKING CHANGE" || matches[1] == "BREAKING-CHANGE" {
				cm.IsBreaking = true
			}
		} else if currentFooter != nil {
			// Multi-line footer value
			currentFooter.Value += "\n" + line
		}
	}

	if currentFooter != nil {
		cm.Footers = append(cm.Footers, *currentFooter)
	}
}
