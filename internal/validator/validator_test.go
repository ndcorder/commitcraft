package validator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kexxt/commitcraft/internal/types"
)

func defaultCfg() *types.Config {
	return types.DefaultConfig()
}

func TestValidSimpleMessage(t *testing.T) {
	errs := Validate("feat: add login", defaultCfg())
	assert.Empty(t, errs)
}

func TestUnknownType(t *testing.T) {
	errs := Validate("foo: add login", defaultCfg())
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "not allowed")
}

func TestUppercaseDescription(t *testing.T) {
	cfg := defaultCfg()
	errs := Validate("feat: Add login", cfg)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "lowercase")
}

func TestDescriptionEndingWithPeriod(t *testing.T) {
	errs := Validate("feat: add login.", defaultCfg())
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "period")
}

func TestHeaderTooLong(t *testing.T) {
	cfg := defaultCfg()
	cfg.MaxHeaderLength = 20
	errs := Validate("feat: this is a very long description that exceeds the limit", cfg)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "exceeds")
}

func TestScopeNotAllowed(t *testing.T) {
	cfg := defaultCfg()
	cfg.Scopes = []string{"api", "cli"}
	errs := Validate("feat(web): add login", cfg)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "scope")
}

func TestBreakingChangeIsValid(t *testing.T) {
	errs := Validate("feat!: redesign API", defaultCfg())
	assert.Empty(t, errs)
}

func TestMultipleErrors(t *testing.T) {
	cfg := defaultCfg()
	cfg.MaxHeaderLength = 20
	// Unknown type + uppercase + too long
	errs := Validate("foo: This is a description that is way too long for the limit.", cfg)
	assert.True(t, len(errs) >= 2, "expected at least 2 errors, got %d", len(errs))
}

func TestInvalidFormat(t *testing.T) {
	errs := Validate("not a conventional commit", defaultCfg())
	assert.Len(t, errs, 1)
}

func TestValidWithScope(t *testing.T) {
	errs := Validate("fix(auth): resolve token issue", defaultCfg())
	assert.Empty(t, errs)
}

func TestDisabledLowercaseEnforcement(t *testing.T) {
	cfg := defaultCfg()
	cfg.EnforceLowercaseDescription = false
	errs := Validate("feat: Add login", cfg)
	assert.Empty(t, errs)
}

func TestDisabledPeriodEnforcement(t *testing.T) {
	cfg := defaultCfg()
	cfg.EnforceNoPeriod = false
	errs := Validate("feat: add login.", cfg)
	assert.Empty(t, errs)
}

func TestScopeAllowedWhenScopesEmpty(t *testing.T) {
	cfg := defaultCfg()
	cfg.Scopes = []string{}
	errs := Validate("feat(anything): add login", cfg)
	assert.Empty(t, errs)
}

func TestHeaderExactlyAtLimit(t *testing.T) {
	cfg := defaultCfg()
	// "feat: " = 6 chars, so desc needs to be MaxHeaderLength - 6
	desc := strings.Repeat("a", cfg.MaxHeaderLength-6)
	errs := Validate("feat: "+desc, cfg)
	assert.Empty(t, errs)
}
