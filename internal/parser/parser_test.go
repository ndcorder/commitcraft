package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSimpleMessage(t *testing.T) {
	cm, err := Parse("feat: add login")
	require.NoError(t, err)
	assert.Equal(t, "feat", cm.Type)
	assert.Equal(t, "", cm.Scope)
	assert.Equal(t, "add login", cm.Description)
	assert.False(t, cm.IsBreaking)
}

func TestParseWithScope(t *testing.T) {
	cm, err := Parse("fix(auth): resolve token refresh")
	require.NoError(t, err)
	assert.Equal(t, "fix", cm.Type)
	assert.Equal(t, "auth", cm.Scope)
	assert.Equal(t, "resolve token refresh", cm.Description)
}

func TestParseBreakingWithBang(t *testing.T) {
	cm, err := Parse("feat!: redesign API")
	require.NoError(t, err)
	assert.Equal(t, "feat", cm.Type)
	assert.True(t, cm.IsBreaking)
	assert.Equal(t, "redesign API", cm.Description)
}

func TestParseWithBodyAndFooters(t *testing.T) {
	msg := `feat(api): add user endpoint

This adds the /users endpoint.

Reviewed-by: Alice
BREAKING CHANGE: removed /people endpoint`

	cm, err := Parse(msg)
	require.NoError(t, err)
	assert.Equal(t, "feat", cm.Type)
	assert.Equal(t, "api", cm.Scope)
	assert.Equal(t, "add user endpoint", cm.Description)
	assert.Equal(t, "This adds the /users endpoint.", cm.Body)
	assert.True(t, cm.IsBreaking)

	require.Len(t, cm.Footers, 2)
	assert.Equal(t, "Reviewed-by", cm.Footers[0].Key)
	assert.Equal(t, "Alice", cm.Footers[0].Value)
	assert.Equal(t, "BREAKING CHANGE", cm.Footers[1].Key)
	assert.Equal(t, "removed /people endpoint", cm.Footers[1].Value)
}

func TestParseInvalidNoColon(t *testing.T) {
	_, err := Parse("this is not conventional")
	assert.Error(t, err)
}

func TestParseEmptyDescription(t *testing.T) {
	// The regex requires at least one character after ": " so this should fail
	_, err := Parse("feat: ")
	assert.Error(t, err)
}

func TestParseEmptyMessage(t *testing.T) {
	_, err := Parse("")
	assert.Error(t, err)
}

func TestParseBodyOnly(t *testing.T) {
	msg := `fix: correct calculation

The previous formula was wrong.
This fixes it.`

	cm, err := Parse(msg)
	require.NoError(t, err)
	assert.Equal(t, "fix", cm.Type)
	assert.Equal(t, "The previous formula was wrong.\nThis fixes it.", cm.Body)
	assert.Empty(t, cm.Footers)
}

func TestParseFooterWithHash(t *testing.T) {
	msg := `fix: resolve issue

Fixes #123`

	cm, err := Parse(msg)
	require.NoError(t, err)
	require.Len(t, cm.Footers, 1)
	assert.Equal(t, "Fixes", cm.Footers[0].Key)
	assert.Equal(t, "123", cm.Footers[0].Value)
}
