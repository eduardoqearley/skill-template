package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DBPath  string `yaml:"db_path"`
	LogPath string `yaml:"log_path"`
}

func Load() (*Config, error) {
	cfg := defaults()

	path := filepath.Join(os.Getenv("HOME"), ".config", "SKL", "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.LogPath), 0755); err != nil {
		return nil, err
	}

	return cfg, nil
}

func defaults() *Config {
	home := os.Getenv("HOME")
	return &Config{
		DBPath:  filepath.Join(home, ".local", "share", "SKL", "SKL.db"),
		LogPath: filepath.Join(home, ".local", "share", "SKL", "logs", "SKL.log"),
	}
}
