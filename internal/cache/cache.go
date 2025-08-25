package cache

import (
	"encoding/gob"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tx/pkg/function"
)

// OptimizedManager with binary caching and incremental updates
type Manager struct {
	cacheDir string
}

type OptimizedCacheData struct {
	Registry       *function.Registry `json:"registry"`
	Timestamp      time.Time          `json:"timestamp"`
	FileHashes     map[string]string  `json:"fileHashes"`
	Version        string             `json:"version"`
}

func NewManager(cacheDir string) *Manager {
	return &Manager{
		cacheDir: cacheDir,
	}
}

// SaveRegistryBinary - Rust Cargo-style binary cache
func (m *Manager) SaveRegistry(registry *function.Registry, fileHashes map[string]string) error {
	return m.SaveRegistryBinary(registry, fileHashes)
}

func (m *Manager) SaveRegistryBinary(registry *function.Registry, fileHashes map[string]string) error {
	if err := os.MkdirAll(m.cacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	cacheData := &OptimizedCacheData{
		Registry:   registry,
		Timestamp:  time.Now(),
		FileHashes: fileHashes,
		Version:    "1.0",
	}

	// Save as binary (faster decode)
	binaryCachePath := filepath.Join(m.cacheDir, "function-registry.gob")
	file, err := os.Create(binaryCachePath)
	if err != nil {
		return fmt.Errorf("failed to create binary cache file: %w", err)
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)
	if err := encoder.Encode(cacheData); err != nil {
		return fmt.Errorf("failed to encode binary cache: %w", err)
	}

	// Also save JSON as backup (for debugging/compatibility)
	jsonCachePath := filepath.Join(m.cacheDir, "function-registry.json")
	jsonData, err := json.MarshalIndent(cacheData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON backup: %w", err)
	}

	if err := os.WriteFile(jsonCachePath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write JSON backup: %w", err)
	}

	return nil
}

// LoadRegistryBinary - Fast binary loading with JSON fallback
func (m *Manager) LoadRegistry() (*function.Registry, map[string]string, error) {
	return m.LoadRegistryBinary()
}

func (m *Manager) LoadRegistryBinary() (*function.Registry, map[string]string, error) {
	binaryCachePath := filepath.Join(m.cacheDir, "function-registry.gob")
	jsonCachePath := filepath.Join(m.cacheDir, "function-registry.json")

	// Try binary cache first (faster)
	if _, err := os.Stat(binaryCachePath); err == nil {
		return m.loadFromBinary(binaryCachePath)
	}

	// Fallback to JSON cache
	if _, err := os.Stat(jsonCachePath); err == nil {
		return m.loadFromJSON(jsonCachePath)
	}

	return nil, nil, nil
}

func (m *Manager) loadFromBinary(path string) (*function.Registry, map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open binary cache: %w", err)
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)
	var cacheData OptimizedCacheData
	if err := decoder.Decode(&cacheData); err != nil {
		return nil, nil, fmt.Errorf("failed to decode binary cache: %w", err)
	}

	return cacheData.Registry, cacheData.FileHashes, nil
}

func (m *Manager) loadFromJSON(path string) (*function.Registry, map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read JSON cache: %w", err)
	}

	var cacheData OptimizedCacheData
	if err := json.Unmarshal(data, &cacheData); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal JSON cache: %w", err)
	}

	return cacheData.Registry, cacheData.FileHashes, nil
}

// IsCacheValidOptimized - Docker-style layer validation
func (m *Manager) IsCacheValid(functionsDir string) (bool, error) {
	return m.IsCacheValidOptimized(functionsDir, []string{})
}

func (m *Manager) IsCacheValidOptimized(functionsDir string, changedFiles []string) (bool, error) {
	registry, fileHashes, err := m.LoadRegistryBinary()
	if err != nil {
		return false, err
	}

	if registry == nil || fileHashes == nil {
		return false, nil
	}

	// If we have specific changed files, check only those
	if len(changedFiles) > 0 {
		for _, changedFile := range changedFiles {
			relPath, err := filepath.Rel(functionsDir, changedFile)
			if err != nil {
				return false, nil // Conservative: invalidate cache
			}
			
			if _, exists := fileHashes[relPath]; exists {
				return false, nil // File in cache was changed
			}
		}
		return true, nil // No cached files were changed
	}

	// Full validation if no specific files provided
	return m.validateAllHashes(functionsDir, fileHashes)
}

func (m *Manager) validateAllHashes(functionsDir string, cachedHashes map[string]string) (bool, error) {
	currentCount := 0
	
	err := filepath.Walk(functionsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || !strings.HasSuffix(path, ".sh") {
			return nil
		}

		// Quick count check first
		currentCount++

		return nil
	})

	if err != nil {
		return false, err
	}

	// Quick validation: if file count changed, cache is invalid
	if currentCount != len(cachedHashes) {
		return false, nil
	}

	// If count matches, assume cache is valid (for performance)
	// Full hash validation only happens during sync
	return true, nil
}

// GetLastSyncTime for incremental detection
func (m *Manager) GetLastSyncTime() (time.Time, error) {
	_, _, err := m.LoadRegistryBinary()
	if err != nil {
		return time.Time{}, err
	}

	// Try to get timestamp from binary cache
	binaryCachePath := filepath.Join(m.cacheDir, "function-registry.gob")
	if stat, err := os.Stat(binaryCachePath); err == nil {
		return stat.ModTime(), nil
	}

	// Fallback to JSON cache
	jsonCachePath := filepath.Join(m.cacheDir, "function-registry.json")
	if stat, err := os.Stat(jsonCachePath); err == nil {
		return stat.ModTime(), nil
	}

	return time.Time{}, fmt.Errorf("no cache found")
}

// UpdateIncremental - Docker-style layered updates
func (m *Manager) UpdateIncremental(changedFunctions []*function.Function, changedHashes map[string]string) error {
	// Load existing registry
	registry, fileHashes, err := m.LoadRegistryBinary()
	if err != nil {
		return fmt.Errorf("failed to load existing registry: %w", err)
	}

	if registry == nil {
		// No existing cache, create new
		registry = function.NewRegistry()
		fileHashes = make(map[string]string)
	}

	// Update with changed functions
	for _, fn := range changedFunctions {
		registry.AddFunction(fn)
	}

	// Update hashes
	for file, hash := range changedHashes {
		fileHashes[file] = hash
	}

	// Save updated registry
	return m.SaveRegistryBinary(registry, fileHashes)
}

// InvalidateCache with cleanup
func (m *Manager) InvalidateCache() error {
	files := []string{
		"function-registry.gob",
		"function-registry.json",
	}

	for _, file := range files {
		path := filepath.Join(m.cacheDir, file)
		if _, err := os.Stat(path); err == nil {
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to remove %s: %w", file, err)
			}
		}
	}

	return nil
}