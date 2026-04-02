package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	"github.com/spf13/viper"

	"github.com/kexxt/commitcraft/internal/types"
)

// Load finds and parses the commitcraft config from the given path or walks up to repo root.
func Load(path string) (*types.Config, error) {
	cfg := types.DefaultConfig()

	if path == "" {
		path = "."
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return cfg, nil
	}

	// Walk up directories to find config
	dir := absPath
	for {
		found, err := loadFromDir(dir, cfg)
		if err != nil {
			return nil, err
		}
		if found {
			return cfg, nil
		}

		// Check if we've reached the git repo root or filesystem root
		if isRepoRoot(dir) || dir == filepath.Dir(dir) {
			break
		}
		dir = filepath.Dir(dir)
	}

	return cfg, nil
}

func loadFromDir(dir string, cfg *types.Config) (bool, error) {
	// Priority order: .commitcraft.toml, .commitcraft.yaml, .commitcraft.yml, .commitcraft.json, pyproject.toml, package.json
	candidates := []struct {
		filename string
		loader   func(string, *types.Config) error
	}{
		{".commitcraft.toml", loadViperConfig},
		{".commitcraft.yaml", loadViperConfig},
		{".commitcraft.yml", loadViperConfig},
		{".commitcraft.json", loadViperConfig},
		{"pyproject.toml", loadFromPyproject},
		{"package.json", loadFromPackageJSON},
	}

	for _, c := range candidates {
		path := filepath.Join(dir, c.filename)
		if _, err := os.Stat(path); err == nil {
			return true, c.loader(path, cfg)
		}
	}

	return false, nil
}

func loadViperConfig(path string, cfg *types.Config) error {
	v := viper.New()
	v.SetConfigFile(path)

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config %s: %w", path, err)
	}

	return unmarshalViper(v, cfg)
}

func unmarshalViper(v *viper.Viper, cfg *types.Config) error {
	if v.IsSet("types") {
		cfg.Types = v.GetStringSlice("types")
	}
	if v.IsSet("scopes") {
		cfg.Scopes = v.GetStringSlice("scopes")
	}
	if v.IsSet("max_header_length") {
		cfg.MaxHeaderLength = v.GetInt("max_header_length")
	}
	if v.IsSet("enforce_lowercase_description") {
		cfg.EnforceLowercaseDescription = v.GetBool("enforce_lowercase_description")
	}
	if v.IsSet("enforce_no_period") {
		cfg.EnforceNoPeriod = v.GetBool("enforce_no_period")
	}
	if v.IsSet("changelog_file") {
		cfg.ChangelogFile = v.GetString("changelog_file")
	}
	if v.IsSet("changelog_sections") {
		sections := v.GetStringMapString("changelog_sections")
		if len(sections) > 0 {
			cfg.ChangelogSections = sections
		}
	}
	if v.IsSet("version_source") {
		cfg.VersionSource = v.GetString("version_source")
	}
	return nil
}

func loadFromPyproject(path string, cfg *types.Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("could not read %s: %w", path, err)
	}

	var pyproject map[string]interface{}
	if err := toml.Unmarshal(data, &pyproject); err != nil {
		return fmt.Errorf("could not parse %s: %w", path, err)
	}

	tool, ok := pyproject["tool"].(map[string]interface{})
	if !ok {
		return nil // no [tool] section, not an error
	}

	commitcraftRaw, ok := tool["commitcraft"]
	if !ok {
		return nil // no [tool.commitcraft] section
	}

	// Re-marshal and unmarshal through JSON to map to our config
	ccMap, ok := commitcraftRaw.(map[string]interface{})
	if !ok {
		return nil
	}

	return applyMapToConfig(ccMap, cfg)
}

func loadFromPackageJSON(path string, cfg *types.Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("could not read %s: %w", path, err)
	}

	var pkg map[string]interface{}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("could not parse %s: %w", path, err)
	}

	commitcraftRaw, ok := pkg["commitcraft"]
	if !ok {
		return nil // no "commitcraft" key
	}

	ccMap, ok := commitcraftRaw.(map[string]interface{})
	if !ok {
		return nil
	}

	return applyMapToConfig(ccMap, cfg)
}

func applyMapToConfig(m map[string]interface{}, cfg *types.Config) error {
	// Marshal to JSON and then use viper to parse
	jsonData, err := json.Marshal(m)
	if err != nil {
		return err
	}

	v := viper.New()
	v.SetConfigType("json")
	if err := v.ReadConfig(strings.NewReader(string(jsonData))); err != nil {
		return err
	}

	return unmarshalViper(v, cfg)
}

func isRepoRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}
