package tx

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"tx/internal/cache"
	"tx/pkg/workspace"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"l"},
	Short:   "List all discovered functions",
	Long:    `List all functions discovered in the workspace with their metadata.`,
	RunE:    runList,
}

var (
	category  string
	showPaths bool
)

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&category, "category", "c", "", "Filter by category")
	listCmd.Flags().BoolVar(&showPaths, "paths", false, "Show file paths")
}

func runList(cmd *cobra.Command, args []string) error {
	workspaceDir, err := getWorkspaceDir()
	if err != nil {
		return fmt.Errorf("failed to resolve workspace: %w", err)
	}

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

	functions := make([]string, 0, len(registry.Functions))
	for name := range registry.Functions {
		if category == "" || registry.Functions[name].Category == category {
			functions = append(functions, name)
		}
	}

	if len(functions) == 0 {
		if category != "" {
			fmt.Printf("No functions found in category: %s\n", category)
		} else {
			fmt.Println("No functions found")
		}
		return nil
	}

	sort.Strings(functions)

	// Group functions by category
	categories := make(map[string][]string)
	for _, name := range functions {
		fn := registry.Functions[name]
		categories[fn.Category] = append(categories[fn.Category], name)
	}

	// Sort category names for consistent output
	var categoryNames []string
	for cat := range categories {
		categoryNames = append(categoryNames, cat)
	}
	sort.Strings(categoryNames)

	if category != "" {
		fmt.Printf("> NX Functions in %s:\n\n", category)
	} else {
		fmt.Printf("> NX Found %d functions:\n\n", len(functions))
	}

	for _, cat := range categoryNames {
		funcNames := categories[cat]

		for _, name := range funcNames {
			fn := registry.Functions[name]
			fmt.Printf("- %s:%s", cat, name)

			if fn.Description != "" {
				fmt.Printf(" (%s)", fn.Description)
			}
			fmt.Println()

			if showPaths {
				fmt.Printf("  %s\n", fn.Path)
			}
		}
	}

	return nil
}
