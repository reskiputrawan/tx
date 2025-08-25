package tx

import (
	"fmt"
	"os"
	"path/filepath"

	"tx/pkg/profiles"

	"github.com/spf13/cobra"
)

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage profiles",
	Long:  `Create, list, and switch between tx profiles for different projects.`,
}

var profileAddCmd = &cobra.Command{
	Use:   "add <name> <path>",
	Short: "Add a new profile",
	Long:  `Add a new profile that references an existing directory containing bash functions.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runProfileAdd,
}

var profileUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Switch to a profile",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfileUse,
}

var profileListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all profiles",
	RunE:  runProfileList,
}

var profileCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current profile",
	RunE:  runProfileCurrent,
}

var profileRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove a profile",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfileRemove,
}

func init() {
	rootCmd.AddCommand(profileCmd)
	profileCmd.AddCommand(profileAddCmd)
	profileCmd.AddCommand(profileUseCmd)
	profileCmd.AddCommand(profileListCmd)
	profileCmd.AddCommand(profileCurrentCmd)
	profileCmd.AddCommand(profileRemoveCmd)
}

func runProfileAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	path := args[1]

	// Convert to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// Check if directory exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", absPath)
	}

	registry, err := profiles.NewRegistry()
	if err != nil {
		return fmt.Errorf("failed to load profile registry: %w", err)
	}

	if err := registry.Create(name, absPath); err != nil {
		return fmt.Errorf("failed to add profile: %w", err)
	}

	// Initialize the workspace directory structure in TX_ROOT
	ws, err := getWorkspaceForProfile(name)
	if err != nil {
		return fmt.Errorf("failed to create profile workspace: %w", err)
	}

	if err := ws.EnsureDirectories(); err != nil {
		return fmt.Errorf("failed to create workspace directories: %w", err)
	}

	fmt.Printf("Added profile '%s' -> %s\n", name, absPath)
	return nil
}

func runProfileUse(cmd *cobra.Command, args []string) error {
	name := args[0]

	registry, err := profiles.NewRegistry()
	if err != nil {
		return fmt.Errorf("failed to load profile registry: %w", err)
	}

	if err := registry.Use(name); err != nil {
		return fmt.Errorf("failed to switch to profile: %w", err)
	}

	path, _ := registry.GetPath(name)
	fmt.Printf("Switched to profile '%s' (%s)\n", name, path)
	return nil
}

func runProfileList(cmd *cobra.Command, args []string) error {
	registry, err := profiles.NewRegistry()
	if err != nil {
		return fmt.Errorf("failed to load profile registry: %w", err)
	}

	if len(registry.Profiles) == 0 {
		fmt.Println("No profiles found")
		return nil
	}

	fmt.Println("Available profiles:")
	for name, entry := range registry.Profiles {
		current := ""
		if name == registry.Current {
			current = " (current)"
		}
		fmt.Printf("  %s: %s%s\n", name, entry.Path, current)
	}

	return nil
}

func runProfileCurrent(cmd *cobra.Command, args []string) error {
	registry, err := profiles.NewRegistry()
	if err != nil {
		return fmt.Errorf("failed to load profile registry: %w", err)
	}

	if registry.Current == "" {
		fmt.Println("No current profile set")
		return nil
	}

	path, err := registry.GetCurrentPath()
	if err != nil {
		return fmt.Errorf("failed to get current profile path: %w", err)
	}

	fmt.Printf("Current profile: %s (%s)\n", registry.Current, path)
	return nil
}

func runProfileRemove(cmd *cobra.Command, args []string) error {
	name := args[0]

	registry, err := profiles.NewRegistry()
	if err != nil {
		return fmt.Errorf("failed to load profile registry: %w", err)
	}

	if err := registry.Remove(name); err != nil {
		return fmt.Errorf("failed to remove profile: %w", err)
	}

	fmt.Printf("Removed profile '%s'\n", name)
	return nil
}
