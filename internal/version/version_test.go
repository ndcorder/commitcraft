package version

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kexxt/commitcraft/internal/types"
)

func TestCalculateBumpFeat(t *testing.T) {
	msgs := []string{"feat: add login", "fix: typo"}
	bump := CalculateBump(msgs)
	assert.Equal(t, types.Minor, bump)
}

func TestCalculateBumpFixOnly(t *testing.T) {
	msgs := []string{"fix: resolve crash", "fix: typo"}
	bump := CalculateBump(msgs)
	assert.Equal(t, types.Patch, bump)
}

func TestCalculateBumpBreaking(t *testing.T) {
	msgs := []string{"feat!: redesign API", "fix: typo"}
	bump := CalculateBump(msgs)
	assert.Equal(t, types.Major, bump)
}

func TestCalculateBumpBreakingFooter(t *testing.T) {
	msgs := []string{"feat: new thing\n\nBREAKING CHANGE: removed old thing"}
	bump := CalculateBump(msgs)
	assert.Equal(t, types.Major, bump)
}

func TestCalculateBumpMixedTakesHighest(t *testing.T) {
	msgs := []string{"fix: bug", "feat: feature", "docs: readme"}
	bump := CalculateBump(msgs)
	assert.Equal(t, types.Minor, bump)
}

func TestApplyBumpMinor(t *testing.T) {
	result, err := ApplyBump("1.2.3", types.Minor)
	require.NoError(t, err)
	assert.Equal(t, "1.3.0", result)
}

func TestApplyBumpMajor(t *testing.T) {
	result, err := ApplyBump("0.1.0", types.Major)
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", result)
}

func TestApplyBumpPatch(t *testing.T) {
	result, err := ApplyBump("1.2.3", types.Patch)
	require.NoError(t, err)
	assert.Equal(t, "1.2.4", result)
}

func TestApplyBumpInvalidVersion(t *testing.T) {
	_, err := ApplyBump("invalid", types.Patch)
	assert.Error(t, err)
}

func TestGetCurrentVersionFromTag(t *testing.T) {
	dir := t.TempDir()
	setupGitRepo(t, dir)
	runGit(t, dir, "commit", "--allow-empty", "-m", "initial")
	runGit(t, dir, "tag", "v1.0.0")

	cfg := types.DefaultConfig()
	cfg.VersionSource = "tag"

	v, err := GetCurrentVersion(cfg, dir)
	require.NoError(t, err)
	assert.Equal(t, "v1.0.0", v)
}

func TestGetCurrentVersionFromPyproject(t *testing.T) {
	dir := t.TempDir()
	pyproject := `[project]
name = "myapp"
version = "2.1.0"
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte(pyproject), 0644))

	cfg := types.DefaultConfig()
	cfg.VersionSource = "pyproject"

	v, err := GetCurrentVersion(cfg, dir)
	require.NoError(t, err)
	assert.Equal(t, "2.1.0", v)
}

func TestGetCurrentVersionFromPackageJSON(t *testing.T) {
	dir := t.TempDir()
	pkg := `{"name": "myapp", "version": "3.0.1"}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0644))

	cfg := types.DefaultConfig()
	cfg.VersionSource = "package.json"

	v, err := GetCurrentVersion(cfg, dir)
	require.NoError(t, err)
	assert.Equal(t, "3.0.1", v)
}

func TestGetCurrentVersionFromCargo(t *testing.T) {
	dir := t.TempDir()
	cargo := `[package]
name = "myapp"
version = "0.5.2"
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(cargo), 0644))

	cfg := types.DefaultConfig()
	cfg.VersionSource = "cargo"

	v, err := GetCurrentVersion(cfg, dir)
	require.NoError(t, err)
	assert.Equal(t, "0.5.2", v)
}

func TestGetCurrentVersionFromFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "VERSION"), []byte("1.2.3\n"), 0644))

	cfg := types.DefaultConfig()
	cfg.VersionSource = "file:VERSION"

	v, err := GetCurrentVersion(cfg, dir)
	require.NoError(t, err)
	assert.Equal(t, "1.2.3", v)
}

func setupGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "commit.gpgsign", "false")
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmdArgs := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %s\n%s", args, err, out)
	}
}
