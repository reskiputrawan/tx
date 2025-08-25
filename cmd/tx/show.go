package tx

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"tx/internal/cache"
	"tx/pkg/workspace"
)

var showCmd = &cobra.Command{
	Use:   "show <function_name>",
	Short: "Show function source code",
	Long:  `Display the source code of a specific function.`,
	Args:  cobra.RangeArgs(0, 1),
	RunE:  runShow,
}

var showWorkspaceDir bool

func init() {
	rootCmd.AddCommand(showCmd)
	showCmd.Flags().BoolVar(&showWorkspaceDir, "workspace-dir", false, "Print workspace directory path only")
}

func runShow(cmd *cobra.Command, args []string) error {
	workspaceDir, err := getWorkspaceDir()
	if err != nil {
		return fmt.Errorf("failed to resolve workspace: %w", err)
	}

	// If --workspace-dir flag is used, just print the directory and exit
	if showWorkspaceDir {
		fmt.Print(workspaceDir)
		return nil
	}

	if len(args) == 0 {
		return fmt.Errorf("function name required when not using --workspace-dir")
	}
	functionName := args[0]
	ws, err := workspace.NewWorkspace(workspaceDir, "")
	if err != nil {
		return fmt.Errorf("failed to load workspace: %w", err)
	}

	cacheManager := cache.NewManager(ws.CachePath())
	registry, _, err := cacheManager.LoadRegistry()
	if err != nil {
		return fmt.Errorf("failed to load registry: %w", err)
	}

	if registry == nil {
		return fmt.Errorf("no cached registry found, run 'tx sync' first")
	}

	fn, exists := registry.GetFunction(functionName)
	if !exists {
		return fmt.Errorf("function '%s' not found", functionName)
	}

	fmt.Printf("Function: %s\n", fn.Name)
	fmt.Printf("Category: %s\n", fn.Category)
	if fn.Description != "" {
		fmt.Printf("Description: %s\n", fn.Description)
	}
	fmt.Printf("File: %s\n", fn.Path)
	if lineStr, hasLine := fn.Metadata["line"]; hasLine {
		fmt.Printf("Line: %s\n", lineStr)
	}
	fmt.Println()

	// Extract and display the function definition
	err = showFunctionSource(fn.Path, fn.Name)
	if err != nil {
		return fmt.Errorf("failed to show function source: %w", err)
	}

	return nil
}

func showFunctionSource(filePath, functionName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	inFunction := false
	braceCount := 0
	foundFunction := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check if this line starts the target function
		if strings.Contains(line, functionName+"()") && strings.Contains(line, "{") {
			inFunction = true
			foundFunction = true
			braceCount = strings.Count(line, "{") - strings.Count(line, "}")
			fmt.Printf("%4d | %s\n", lineNum, line)
			continue
		}

		if inFunction {
			fmt.Printf("%4d | %s\n", lineNum, line)
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")

			if braceCount <= 0 {
				break
			}
		}
	}

	if !foundFunction {
		return fmt.Errorf("function definition not found in file")
	}

	return scanner.Err()
}
