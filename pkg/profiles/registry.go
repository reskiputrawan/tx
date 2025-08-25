package profiles

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type ProfileEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Registry struct {
	registryPath string
	Profiles     map[string]*ProfileEntry `json:"profiles"`
	Current      string                   `json:"current"`
}

func NewRegistry() (*Registry, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	registryPath := filepath.Join(home, ".config", "tx", "profiles.json")

	r := &Registry{
		registryPath: registryPath,
		Profiles:     make(map[string]*ProfileEntry),
	}

	if err := r.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load registry: %w", err)
	}

	return r, nil
}

func (r *Registry) load() error {
	data, err := os.ReadFile(r.registryPath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, r)
}

func (r *Registry) save() error {
	dir := filepath.Dir(r.registryPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal registry: %w", err)
	}

	return os.WriteFile(r.registryPath, data, 0644)
}

func (r *Registry) Create(name, path string) error {
	if _, exists := r.Profiles[name]; exists {
		return fmt.Errorf("profile '%s' already exists", name)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	r.Profiles[name] = &ProfileEntry{
		Name: name,
		Path: absPath,
	}

	return r.save()
}

func (r *Registry) Remove(name string) error {
	if _, exists := r.Profiles[name]; !exists {
		return fmt.Errorf("profile '%s' does not exist", name)
	}

	delete(r.Profiles, name)

	if r.Current == name {
		r.Current = ""
	}

	return r.save()
}

func (r *Registry) Use(name string) error {
	if _, exists := r.Profiles[name]; !exists {
		return fmt.Errorf("profile '%s' does not exist", name)
	}

	r.Current = name
	return r.save()
}

func (r *Registry) GetPath(name string) (string, error) {
	if entry, exists := r.Profiles[name]; exists {
		return entry.Path, nil
	}
	return "", fmt.Errorf("profile '%s' does not exist", name)
}

func (r *Registry) GetCurrentPath() (string, error) {
	if r.Current == "" {
		return "", fmt.Errorf("no current profile set")
	}
	return r.GetPath(r.Current)
}
