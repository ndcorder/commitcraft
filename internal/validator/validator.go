package validator

import (
	"fmt"
	"unicode"

	"github.com/kexxt/commitcraft/internal/parser"
	"github.com/kexxt/commitcraft/internal/types"
)

// Validate validates a commit message against the given config and returns all errors found.
func Validate(message string, cfg *types.Config) []types.ValidationError {
	var errs []types.ValidationError

	cm, err := parser.Parse(message)
	if err != nil {
		return []types.ValidationError{{Message: err.Error(), Line: 1}}
	}

	// Check type is allowed
	if !contains(cfg.Types, cm.Type) {
		errs = append(errs, types.ValidationError{
			Message: fmt.Sprintf("type %q is not allowed; allowed types: %v", cm.Type, cfg.Types),
			Line:    1,
		})
	}

	// Check scope is allowed (only if scopes list is non-empty)
	if len(cfg.Scopes) > 0 && cm.Scope != "" && !contains(cfg.Scopes, cm.Scope) {
		errs = append(errs, types.ValidationError{
			Message: fmt.Sprintf("scope %q is not allowed; allowed scopes: %v", cm.Scope, cfg.Scopes),
			Line:    1,
		})
	}

	// Check description is not empty
	if cm.Description == "" {
		errs = append(errs, types.ValidationError{
			Message: "description is empty",
			Line:    1,
		})
	}

	// Check description starts with lowercase
	if cfg.EnforceLowercaseDescription && len(cm.Description) > 0 && unicode.IsUpper(rune(cm.Description[0])) {
		errs = append(errs, types.ValidationError{
			Message: "description must start with a lowercase letter",
			Line:    1,
		})
	}

	// Check description does not end with period
	if cfg.EnforceNoPeriod && len(cm.Description) > 0 && cm.Description[len(cm.Description)-1] == '.' {
		errs = append(errs, types.ValidationError{
			Message: "description must not end with a period",
			Line:    1,
		})
	}

	// Check header length
	header := headerString(cm)
	if len(header) > cfg.MaxHeaderLength {
		errs = append(errs, types.ValidationError{
			Message: fmt.Sprintf("header length %d exceeds maximum %d", len(header), cfg.MaxHeaderLength),
			Line:    1,
		})
	}

	return errs
}

func headerString(cm *types.CommitMessage) string {
	h := cm.Type
	if cm.Scope != "" {
		h += "(" + cm.Scope + ")"
	}
	if cm.IsBreaking {
		h += "!"
	}
	h += ": " + cm.Description
	return h
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
