package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	WorkDir string `json:"workdir"`
}

func configPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting home directory:", err)
		os.Exit(1)
	}
	return filepath.Join(home, ".go-learn.json")
}

func LoadConfig() *Config {
	path := configPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil
	}
	return &cfg
}

func SaveConfig(cfg *Config) error {
	path := configPath()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func GetWorkDir() string {
	cfg := LoadConfig()
	if cfg == nil || cfg.WorkDir == "" {
		return ""
	}
	expanded := os.ExpandEnv(cfg.WorkDir)
	return expanded
}

func SetWorkDir(dir string) error {
	expanded := os.ExpandEnv(dir)
	if _, err := os.Stat(expanded); os.IsNotExist(err) {
		if err := os.MkdirAll(expanded, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}
	cfg := LoadConfig()
	if cfg == nil {
		cfg = &Config{}
	}
	cfg.WorkDir = dir
	return SaveConfig(cfg)
}
