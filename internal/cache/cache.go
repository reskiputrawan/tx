package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tx/pkg/function"
)

type Manager struct {
	cacheDir string
}

type CacheData struct {
	Registry   *function.Registry `json:"registry"`
	Timestamp  time.Time          `json:"timestamp"`
	FileHashes map[string]string  `json:"fileHashes"`
}

func NewManager(cacheDir string) *Manager {
	return &Manager{
		cacheDir: cacheDir,
	}
}

func (m *Manager) SaveRegistry(registry *function.Registry, fileHashes map[string]string) error {
	if err := os.MkdirAll(m.cacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	cacheData := &CacheData{
		Registry:   registry,
		Timestamp:  time.Now(),
		FileHashes: fileHashes,
	}

	data, err := json.MarshalIndent(cacheData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}

	cachePath := filepath.Join(m.cacheDir, "function-registry.json")
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write cache file: %w", err)
	}

	return nil
}

func (m *Manager) LoadRegistry() (*function.Registry, map[string]string, error) {
	cachePath := filepath.Join(m.cacheDir, "function-registry.json")

	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		return nil, nil, nil
	}

	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read cache file: %w", err)
	}

	var cacheData CacheData
	if err := json.Unmarshal(data, &cacheData); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal cache data: %w", err)
	}

	return cacheData.Registry, cacheData.FileHashes, nil
}

func (m *Manager) InvalidateCache() error {
	cachePath := filepath.Join(m.cacheDir, "function-registry.json")

	if _, err := os.Stat(cachePath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return os.Remove(cachePath)
}

func (m *Manager) IsCacheValid(functionsDir string) (bool, error) {
	registry, fileHashes, err := m.LoadRegistry()
	if err != nil {
		return false, err
	}

	if registry == nil {
		return false, nil
	}

	currentHashes, err := m.CalculateFileHashes(functionsDir)
	if err != nil {
		return false, err
	}

	if len(fileHashes) != len(currentHashes) {
		return false, nil
	}

	for file, hash := range fileHashes {
		if currentHashes[file] != hash {
			return false, nil
		}
	}

	return true, nil
}

func (m *Manager) CalculateFileHashes(functionsDir string) (map[string]string, error) {
	hashes := make(map[string]string)

	err := filepath.Walk(functionsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".sh" {
			relPath, err := filepath.Rel(functionsDir, path)
			if err != nil {
				return err
			}

			hash := fmt.Sprintf("%d_%d", info.Size(), info.ModTime().Unix())
			hashes[relPath] = hash
		}

		return nil
	})

	return hashes, err
}
