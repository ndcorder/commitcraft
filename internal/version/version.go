package version

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/kexxt/commitcraft/internal/parser"
	"github.com/kexxt/commitcraft/internal/types"
)

// SuggestBump analyzes commits since the last tag and suggests a version bump.
func SuggestBump(repoPath string, currentVersion string, cfg *types.Config) (string, string, types.VersionBump, error) {
	if currentVersion == "" {
		var err error
		currentVersion, err = GetCurrentVersion(cfg, repoPath)
		if err != nil {
			currentVersion = "0.0.0"
		}
	}

	// Strip leading 'v' for parsing
	cleanVersion := strings.TrimPrefix(currentVersion, "v")

	commits, err := getCommitsSinceTag(repoPath, currentVersion)
	if err != nil {
		// If no tags, get all commits
		commits, err = getAllCommits(repoPath)
		if err != nil {
			return cleanVersion, cleanVersion, types.Patch, fmt.Errorf("failed to get commits: %w", err)
		}
	}

	bump := CalculateBump(commits)
	next, err := ApplyBump(cleanVersion, bump)
	if err != nil {
		return cleanVersion, cleanVersion, bump, err
	}

	return cleanVersion, next, bump, nil
}

// CalculateBump determines the version bump level from a list of commit messages.
func CalculateBump(messages []string) types.VersionBump {
	bump := types.Patch

	for _, msg := range messages {
		cm, err := parser.Parse(msg)
		if err != nil {
			continue
		}

		if cm.IsBreaking {
			return types.Major
		}

		if cm.Type == "feat" && bump < types.Minor {
			bump = types.Minor
		}
	}

	return bump
}

// ApplyBump applies a version bump to a semver string and returns the new version.
func ApplyBump(version string, bump types.VersionBump) (string, error) {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver: %s", version)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid major version: %s", parts[0])
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid minor version: %s", parts[1])
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", fmt.Errorf("invalid patch version: %s", parts[2])
	}

	switch bump {
	case types.Major:
		major++
		minor = 0
		patch = 0
	case types.Minor:
		minor++
		patch = 0
	case types.Patch:
		patch++
	}

	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

// GetCurrentVersion reads the current version based on the configured source.
func GetCurrentVersion(cfg *types.Config, repoPath string) (string, error) {
	source := cfg.VersionSource
	if source == "" {
		source = "tag"
	}

	switch {
	case source == "tag":
		return getVersionFromTag(repoPath)
	case source == "pyproject":
		return getVersionFromPyproject(repoPath)
	case source == "package.json":
		return getVersionFromPackageJSON(repoPath)
	case source == "cargo":
		return getVersionFromCargo(repoPath)
	case strings.HasPrefix(source, "file:"):
		path := strings.TrimPrefix(source, "file:")
		return getVersionFromFile(filepath.Join(repoPath, path))
	default:
		return "", fmt.Errorf("unknown version source: %s", source)
	}
}

func getVersionFromTag(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "describe", "--tags", "--abbrev=0")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("no tags found: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func getVersionFromPyproject(repoPath string) (string, error) {
	data, err := os.ReadFile(filepath.Join(repoPath, "pyproject.toml"))
	if err != nil {
		return "", fmt.Errorf("could not read pyproject.toml: %w", err)
	}

	var pyproject map[string]interface{}
	if err := toml.Unmarshal(data, &pyproject); err != nil {
		return "", fmt.Errorf("could not parse pyproject.toml: %w", err)
	}

	project, ok := pyproject["project"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("pyproject.toml missing [project] section")
	}

	version, ok := project["version"].(string)
	if !ok {
		return "", fmt.Errorf("pyproject.toml [project].version not found or not a string")
	}

	return version, nil
}

func getVersionFromPackageJSON(repoPath string) (string, error) {
	data, err := os.ReadFile(filepath.Join(repoPath, "package.json"))
	if err != nil {
		return "", fmt.Errorf("could not read package.json: %w", err)
	}

	var pkg map[string]interface{}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return "", fmt.Errorf("could not parse package.json: %w", err)
	}

	version, ok := pkg["version"].(string)
	if !ok {
		return "", fmt.Errorf("package.json missing version field")
	}

	return version, nil
}

func getVersionFromCargo(repoPath string) (string, error) {
	data, err := os.ReadFile(filepath.Join(repoPath, "Cargo.toml"))
	if err != nil {
		return "", fmt.Errorf("could not read Cargo.toml: %w", err)
	}

	var cargo map[string]interface{}
	if err := toml.Unmarshal(data, &cargo); err != nil {
		return "", fmt.Errorf("could not parse Cargo.toml: %w", err)
	}

	pkg, ok := cargo["package"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("Cargo.toml missing [package] section")
	}

	version, ok := pkg["version"].(string)
	if !ok {
		return "", fmt.Errorf("Cargo.toml [package].version not found or not a string")
	}

	return version, nil
}

func getVersionFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("could not read version file %s: %w", path, err)
	}
	return strings.TrimSpace(string(data)), nil
}

func getCommitsSinceTag(repoPath string, tag string) ([]string, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--format=%s", tag+"..HEAD")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func getAllCommits(repoPath string) ([]string, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--format=%s")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return splitLines(string(out)), nil
}

func splitLines(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
