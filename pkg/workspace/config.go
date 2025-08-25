package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	FunctionsDir string            `json:"functionsDir"`
	CacheDir     string            `json:"cacheDir"`
	GeneratedDir string            `json:"generatedDir"`
	Settings     map[string]string `json:"settings"`
}

type Workspace struct {
	Config        *Config
	RootPath      string
	FunctionsRoot string
}

func NewWorkspace(rootPath, functionsRoot string) (*Workspace, error) {
	configPath := filepath.Join(rootPath, "workspace.json")

	var config *Config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		config = &Config{
			Name:         "tx-workspace",
			Version:      "1.0.0",
			FunctionsDir: "functions",
			CacheDir:     "cache",
			GeneratedDir: "generated",
			Settings:     make(map[string]string),
		}

		if err := saveConfig(configPath, config); err != nil {
			return nil, fmt.Errorf("failed to create workspace config: %w", err)
		}
	} else {
		config, err = loadConfig(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load workspace config: %w", err)
		}
	}

	return &Workspace{
		Config:        config,
		RootPath:      rootPath,
		FunctionsRoot: functionsRoot,
	}, nil
}

func (w *Workspace) FunctionsPath() string {
	if w.FunctionsRoot != "" {
		return w.FunctionsRoot
	}
	return filepath.Join(w.RootPath, w.Config.FunctionsDir)
}

func (w *Workspace) CachePath() string {
	return filepath.Join(w.RootPath, w.Config.CacheDir)
}

func (w *Workspace) GeneratedPath() string {
	return filepath.Join(w.RootPath, w.Config.GeneratedDir)
}

func (w *Workspace) EnsureDirectories() error {
	dirs := []string{
		w.FunctionsPath(),
		w.CachePath(),
		w.GeneratedPath(),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func saveConfig(path string, config *Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
