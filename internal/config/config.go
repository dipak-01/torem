package config

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config stores user preferences such as theme and background transparency.
type Config struct {
	Theme       string `yaml:"theme" json:"theme"`
	Transparent bool   `yaml:"transparent" json:"transparent"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Theme:       "mocha",
		Transparent: true,
	}
}

// FilePath returns ~/.config/torem/config.yaml (or $XDG_CONFIG_HOME/torem/config.yaml).
func FilePath() (string, error) {
	if env := strings.TrimSpace(os.Getenv("TOREM_CONFIG_DIR")); env != "" {
		return filepath.Join(env, "config.yaml"), nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "torem", "config.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "torem", "config.yaml"), nil
}

// Load reads the config file, returning Default() if it does not exist yet.
func Load() Config {
	cfg := Default()
	path, err := FilePath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	_ = yaml.Unmarshal(data, &cfg)
	if strings.TrimSpace(cfg.Theme) == "" {
		cfg.Theme = "mocha"
	}
	return cfg
}

// Save writes cfg to disk.
func Save(cfg Config) error {
	path, err := FilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
