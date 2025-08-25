package tx

import (
	"fmt"
	"os"
	"path/filepath"

	"tx/pkg/profiles"
	"tx/pkg/workspace"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var profileName string

var rootCmd = &cobra.Command{
	Use:   "tx",
	Short: "Intelligent shell function manager",
	Long: `tx is a high-performance CLI tool that provides intelligent management 
of bash functions and command aliases with dependency-aware loading.`,
	SilenceErrors: true,
	SilenceUsage:  true,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&profileName, "profile", "p", "", "profile name")
	viper.BindPFlag("profile", rootCmd.PersistentFlags().Lookup("profile"))
}

func getWorkspaceDir() (string, error) {
	// Priority 1: --profile flag
	if profile := viper.GetString("profile"); profile != "" {
		return getProfileWorkspaceDir(profile)
	}

	// Priority 2: current profile from registry
	registry, err := profiles.NewRegistry()
	if err == nil && registry.Current != "" {
		return getProfileWorkspaceDir(registry.Current)
	}

	// Priority 3: TX_WORKSPACE env var
	if ws := os.Getenv("TX_WORKSPACE"); ws != "" {
		return ws, nil
	}

	// Priority 4: default
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	return filepath.Join(home, ".local", "share", "tx"), nil
}

func getProfileWorkspaceDir(profileName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	// TX files go in TX_ROOT/profiles/{profile_name}/
	return filepath.Join(home, ".local", "share", "tx", "profiles", profileName), nil
}

func getProfileFunctionsDir(profileName string) (string, error) {
	registry, err := profiles.NewRegistry()
	if err != nil {
		return "", fmt.Errorf("failed to load profile registry: %w", err)
	}

	path, err := registry.GetPath(profileName)
	if err != nil {
		return "", fmt.Errorf("profile '%s' not found", profileName)
	}
	return path, nil
}

func getWorkspaceForProfile(profileName string) (*workspace.Workspace, error) {
	workspaceDir, err := getProfileWorkspaceDir(profileName)
	if err != nil {
		return nil, err
	}

	// Ensure the workspace directory exists
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workspace directory: %w", err)
	}

	functionsDir, err := getProfileFunctionsDir(profileName)
	if err != nil {
		return nil, err
	}

	return workspace.NewWorkspace(workspaceDir, functionsDir)
}
