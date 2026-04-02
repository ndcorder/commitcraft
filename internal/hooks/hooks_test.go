package hooks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHooksDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	hooksDir := filepath.Join(dir, ".git", "hooks")
	require.NoError(t, os.MkdirAll(hooksDir, 0755))
	return dir
}

func TestInstallCreatesHook(t *testing.T) {
	dir := setupHooksDir(t)

	err := Install(dir, false)
	require.NoError(t, err)

	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	data, err := os.ReadFile(hookPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# commitcraft")
	assert.Contains(t, string(data), "commitcraft check")
}

func TestInstallSetsExecutablePermission(t *testing.T) {
	dir := setupHooksDir(t)

	err := Install(dir, false)
	require.NoError(t, err)

	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	info, err := os.Stat(hookPath)
	require.NoError(t, err)
	assert.True(t, info.Mode()&0111 != 0, "hook should be executable")
}

func TestInstallExistingHookErrorsWithoutForce(t *testing.T) {
	dir := setupHooksDir(t)

	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	require.NoError(t, os.WriteFile(hookPath, []byte("#!/bin/sh\necho existing"), 0755))

	err := Install(dir, false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestInstallForceOverwrites(t *testing.T) {
	dir := setupHooksDir(t)

	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	require.NoError(t, os.WriteFile(hookPath, []byte("#!/bin/sh\necho existing"), 0755))

	err := Install(dir, true)
	require.NoError(t, err)

	data, err := os.ReadFile(hookPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# commitcraft")
}

func TestUninstallRemovesHook(t *testing.T) {
	dir := setupHooksDir(t)

	require.NoError(t, Install(dir, false))

	err := Uninstall(dir)
	require.NoError(t, err)

	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	_, err = os.Stat(hookPath)
	assert.True(t, os.IsNotExist(err))
}

func TestUninstallNonExistentIsNoOp(t *testing.T) {
	dir := setupHooksDir(t)
	err := Uninstall(dir)
	assert.NoError(t, err)
}

func TestUninstallRefusesNonCommitcraftHook(t *testing.T) {
	dir := setupHooksDir(t)
	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	require.NoError(t, os.WriteFile(hookPath, []byte("#!/bin/sh\necho other tool"), 0755))

	err := Uninstall(dir)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not installed by commitcraft")
}
