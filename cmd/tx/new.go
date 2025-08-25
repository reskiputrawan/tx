package tx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"tx/pkg/profiles"
)

var newCmd = &cobra.Command{
	Use:   "new <category/function_name>",
	Short: "Create a new function template",
	Long:  `Create a new function file with a basic template.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runNew,
}

var (
	template string
)

func init() {
	rootCmd.AddCommand(newCmd)
	newCmd.Flags().StringVarP(&template, "template", "t", "basic", "Template type (basic, docker, network, git)")
}

func runNew(cmd *cobra.Command, args []string) error {
	functionPath := args[0]

	// Get current profile name
	profileName := viper.GetString("profile")
	if profileName == "" {
		registry, err := profiles.NewRegistry()
		if err != nil {
			return fmt.Errorf("failed to load profile registry: %w", err)
		}
		if registry.Current == "" {
			return fmt.Errorf("no active profile. Use 'tx profile use <name>' to set one")
		}
		profileName = registry.Current
	}

	// Get workspace configured for the specific profile
	ws, err := getWorkspaceForProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load workspace for profile '%s': %w", profileName, err)
	}

	// Parse category/function_name
	parts := strings.Split(functionPath, "/")
	if len(parts) != 2 {
		return fmt.Errorf("function path must be in format 'category/function_name' (e.g., 'utils/test', 'network/check_ssl')")
	}

	category := parts[0]
	functionName := parts[1]

	// Check if function name conflicts with system commands
	if isReservedName(functionName) {
		return fmt.Errorf("function name '%s' conflicts with system command or reserved word. Try '%s_%s' or '%s_func' instead",
			functionName, category, functionName, functionName)
	}

	// Create category directory
	categoryDir := filepath.Join(ws.FunctionsPath(), category)
	if err := os.MkdirAll(categoryDir, 0755); err != nil {
		return fmt.Errorf("failed to create category directory: %w", err)
	}

	// Determine file name (use category name if multiple functions will go in same file)
	fileName := fmt.Sprintf("%s.sh", functionName)
	filePath := filepath.Join(categoryDir, fileName)

	// Check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		return fmt.Errorf("file already exists: %s", filePath)
	}

	// Generate template content
	content, err := getTemplate(template, functionName, category)
	if err != nil {
		return fmt.Errorf("failed to generate template: %w", err)
	}

	// Write file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("Created function: %s\n", filePath)
	fmt.Printf("Edit the file and run 'tx sync' to make it available\n")

	return nil
}

func getTemplate(templateType, functionName, category string) (string, error) {
	switch templateType {
	case "basic":
		return fmt.Sprintf(`#!/bin/bash

# @tx:export %s Description for %s function
%s() {
    local arg1=${1}
    
    if [[ -z "$arg1" ]]; then
        echo "Usage: %s <arg1>"
        return 1
    fi
    
    # TODO: Implement function logic
    echo "Function %s called with: $arg1"
}
`, functionName, functionName, functionName, functionName, functionName), nil

	case "docker":
		return fmt.Sprintf(`#!/bin/bash

# @tx:export %s Docker utility function
%s() {
    local container=${1}
    
    if [[ -z "$container" ]]; then
        echo "Usage: %s <container_name>"
        return 1
    fi
    
    if ! docker ps -q -f name="$container" | grep -q .; then
        echo "Container '$container' not found or not running"
        return 1
    fi
    
    # TODO: Implement Docker operation
    docker exec -it "$container" bash
}
`, functionName, functionName, functionName), nil

	case "network":
		return fmt.Sprintf(`#!/bin/bash

# @tx:export %s Network utility function
%s() {
    local host=${1:-localhost}
    local port=${2:-80}
    
    if ! command -v nc >/dev/null 2>&1; then
        echo "Error: netcat (nc) not found"
        return 1
    fi
    
    # TODO: Implement network operation
    nc -z "$host" "$port" 2>/dev/null
    if [[ $? -eq 0 ]]; then
        echo "$host:$port is reachable"
    else
        echo "$host:$port is not reachable"
        return 1
    fi
}
`, functionName, functionName), nil

	case "git":
		return fmt.Sprintf(`#!/bin/bash

# @tx:export %s Git utility function
%s() {
    if ! git rev-parse --git-dir > /dev/null 2>&1; then
        echo "Error: Not in a git repository"
        return 1
    fi
    
    # TODO: Implement git operation
    git status --porcelain
}
`, functionName, functionName), nil

	default:
		return "", fmt.Errorf("unknown template type: %s", templateType)
	}
}

func isReservedName(name string) bool {
	if len(name) == 0 {
		return true
	}

	// Check if name is a valid identifier
	if !regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`).MatchString(name) {
		return true
	}

	// Check if command exists in PATH (covers builtins and system commands)
	_, err := exec.LookPath(name)
	return err == nil
}
