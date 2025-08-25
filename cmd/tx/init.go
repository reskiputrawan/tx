package tx

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"tx/pkg/workspace"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize workspace or output shell integration",
	Long: `Initialize a new tx workspace with default directory structure and configuration.

Usage:
  tx init                    # Initialize workspace  
  tx init --shell            # Output shell integration with completion
  source <(tx init --shell)  # Load shell integration and tab completion`,
	RunE: runInit,
}

var shellFlag bool

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().BoolVar(&shellFlag, "shell", false, "Output shell integration script")
}

func runInit(cmd *cobra.Command, args []string) error {
	// If --shell flag is used, output shell integration script
	if shellFlag {
		return outputShellIntegration()
	}

	// Normal workspace initialization
	workspaceDir, err := getWorkspaceDir()
	if err != nil {
		return fmt.Errorf("failed to resolve workspace: %w", err)
	}

	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		return fmt.Errorf("failed to create workspace directory: %w", err)
	}

	ws, err := workspace.NewWorkspace(workspaceDir, "")
	if err != nil {
		return fmt.Errorf("failed to initialize workspace: %w", err)
	}

	if err := ws.EnsureDirectories(); err != nil {
		return fmt.Errorf("failed to create workspace directories: %w", err)
	}

	// Check if workspace already initialized
	functionsPath := ws.FunctionsPath()
	if _, err := os.Stat(functionsPath); err == nil {
		fmt.Printf("Workspace already initialized at: %s\n", workspaceDir)
		fmt.Printf("Functions directory: %s\n", functionsPath)
		fmt.Printf("For shell integration and completion, add to your ~/.bashrc: source <(tx init --shell)\n")
		return nil
	}

	fmt.Printf("Initialized tx workspace at: %s\n", workspaceDir)
	fmt.Printf("Functions directory: %s\n", ws.FunctionsPath())
	fmt.Printf("To get started:\n")
	fmt.Printf("  1. Create function files: tx new category/function_name\n")
	fmt.Printf("  2. Add @tx:export annotations to your functions\n")
	fmt.Printf("  3. Run 'tx sync' to discover and export functions\n")
	fmt.Printf("  4. Add to your ~/.bashrc: source <(tx init --shell)\n")

	return nil
}

func outputShellIntegration() error {
	script := `# tx shell integration
TX_ROOT="${TX_ROOT:-$HOME/.local/share/tx}"

# tx command wrapper for shell integration  
tx() {
    local result
    local exit_code
    
    # Use command builtin to bypass function and call external binary
    result=$(command tx "$@")
    exit_code=$?
    
    if [[ $exit_code -eq 0 && "$1" == "sync" ]]; then
        # Reload shell functions after successful sync
        if [[ -f "$TX_ROOT/exports.sh" ]]; then
            source "$TX_ROOT/exports.sh" >/dev/null 2>&1
        fi
    fi
    
    echo "$result"
    return $exit_code
}

`

	fmt.Print(script)

	// Add Cobra completion for the current shell
	if os.Getenv("ZSH_VERSION") != "" {
		return rootCmd.GenZshCompletion(os.Stdout)
	} else if os.Getenv("BASH_VERSION") != "" {
		return rootCmd.GenBashCompletion(os.Stdout)
	} else {
		// Default to zsh completion
		return rootCmd.GenZshCompletion(os.Stdout)
	}
}
