package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	// Create a .git directory to stop directory walking
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, 100, cfg.MaxHeaderLength)
	assert.True(t, cfg.EnforceLowercaseDescription)
	assert.True(t, cfg.EnforceNoPeriod)
	assert.Equal(t, "CHANGELOG.md", cfg.ChangelogFile)
	assert.Equal(t, "tag", cfg.VersionSource)
	assert.Contains(t, cfg.Types, "feat")
	assert.Contains(t, cfg.Types, "fix")
}

func TestLoadFromCommitcraftToml(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	tomlContent := `
types = ["feat", "fix", "custom"]
max_header_length = 72
enforce_no_period = false
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.toml"), []byte(tomlContent), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat", "fix", "custom"}, cfg.Types)
	assert.Equal(t, 72, cfg.MaxHeaderLength)
	assert.False(t, cfg.EnforceNoPeriod)
}

func TestLoadFromCommitcraftYaml(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	yamlContent := `
types:
  - feat
  - fix
  - hotfix
max_header_length: 80
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.yaml"), []byte(yamlContent), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat", "fix", "hotfix"}, cfg.Types)
	assert.Equal(t, 80, cfg.MaxHeaderLength)
}

func TestLoadFromCommitcraftJSON(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	jsonContent := `{
  "types": ["feat", "fix"],
  "max_header_length": 50
}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.json"), []byte(jsonContent), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat", "fix"}, cfg.Types)
	assert.Equal(t, 50, cfg.MaxHeaderLength)
}

func TestLoadFromPyprojectToml(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	content := `
[project]
name = "myapp"

[tool.commitcraft]
types = ["feat", "fix", "perf"]
max_header_length = 60
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte(content), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat", "fix", "perf"}, cfg.Types)
	assert.Equal(t, 60, cfg.MaxHeaderLength)
}

func TestLoadFromPackageJSON(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	content := `{
  "name": "myapp",
  "version": "1.0.0",
  "commitcraft": {
    "types": ["feat", "fix", "chore"],
    "max_header_length": 90
  }
}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(content), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat", "fix", "chore"}, cfg.Types)
	assert.Equal(t, 90, cfg.MaxHeaderLength)
}

func TestTomlPriorityOverPyproject(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	tomlContent := `max_header_length = 72`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.toml"), []byte(tomlContent), 0644))

	pyprojectContent := `
[tool.commitcraft]
max_header_length = 60
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte(pyprojectContent), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, 72, cfg.MaxHeaderLength)
}

func TestPartialConfigMergesWithDefaults(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	tomlContent := `max_header_length = 72`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.toml"), []byte(tomlContent), 0644))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, 72, cfg.MaxHeaderLength)
	// Defaults should still be present
	assert.True(t, cfg.EnforceLowercaseDescription)
	assert.True(t, cfg.EnforceNoPeriod)
	assert.Equal(t, "CHANGELOG.md", cfg.ChangelogFile)
}

func TestWalkUpDirectories(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".git"), 0755))

	tomlContent := `max_header_length = 55`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".commitcraft.toml"), []byte(tomlContent), 0644))

	subdir := filepath.Join(dir, "src", "pkg")
	require.NoError(t, os.MkdirAll(subdir, 0755))

	cfg, err := Load(subdir)
	require.NoError(t, err)
	assert.Equal(t, 55, cfg.MaxHeaderLength)
}
