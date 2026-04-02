package types

// VersionBump represents the type of semantic version bump.
type VersionBump int

const (
	Patch VersionBump = iota
	Minor
	Major
)

func (v VersionBump) String() string {
	switch v {
	case Major:
		return "major"
	case Minor:
		return "minor"
	case Patch:
		return "patch"
	default:
		return "unknown"
	}
}

// CommitMessage represents a parsed conventional commit.
type CommitMessage struct {
	Type        string
	Scope       string
	Description string
	Body        string
	Footers     []Footer
	IsBreaking  bool
}

// Footer represents a git trailer / conventional commit footer.
type Footer struct {
	Key   string
	Value string
}

// ValidationError represents a single validation issue.
type ValidationError struct {
	Message string
	Line    int
}

// ChangelogEntry represents a single entry in a changelog.
type ChangelogEntry struct {
	Type                string
	Scope               string
	Description         string
	Hash                string
	Date                string
	IsBreaking          bool
	BreakingDescription string
}

// Config holds all commitcraft configuration.
type Config struct {
	Types                      []string          `mapstructure:"types" json:"types" toml:"types" yaml:"types"`
	Scopes                     []string          `mapstructure:"scopes" json:"scopes" toml:"scopes" yaml:"scopes"`
	MaxHeaderLength            int               `mapstructure:"max_header_length" json:"max_header_length" toml:"max_header_length" yaml:"max_header_length"`
	EnforceLowercaseDescription bool             `mapstructure:"enforce_lowercase_description" json:"enforce_lowercase_description" toml:"enforce_lowercase_description" yaml:"enforce_lowercase_description"`
	EnforceNoPeriod            bool              `mapstructure:"enforce_no_period" json:"enforce_no_period" toml:"enforce_no_period" yaml:"enforce_no_period"`
	ChangelogFile              string            `mapstructure:"changelog_file" json:"changelog_file" toml:"changelog_file" yaml:"changelog_file"`
	ChangelogSections          map[string]string `mapstructure:"changelog_sections" json:"changelog_sections" toml:"changelog_sections" yaml:"changelog_sections"`
	VersionSource              string            `mapstructure:"version_source" json:"version_source" toml:"version_source" yaml:"version_source"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Types:                       []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"},
		Scopes:                      []string{},
		MaxHeaderLength:             100,
		EnforceLowercaseDescription: true,
		EnforceNoPeriod:             true,
		ChangelogFile:               "CHANGELOG.md",
		ChangelogSections: map[string]string{
			"feat":     "Features",
			"fix":      "Bug Fixes",
			"docs":     "Documentation",
			"style":    "Styles",
			"refactor": "Code Refactoring",
			"perf":     "Performance Improvements",
			"test":     "Tests",
			"build":    "Build System",
			"ci":       "CI",
			"chore":    "Chores",
			"revert":   "Reverts",
		},
		VersionSource: "tag",
	}
}
