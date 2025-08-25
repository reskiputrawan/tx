package tx

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"tx/internal/cache"
	"tx/internal/graph"
	"tx/internal/parser"
	"tx/internal/shell"
	"tx/pkg/function"
	"tx/pkg/profiles"
	"tx/pkg/workspace"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Scan functions and generate shell scripts",
	Long:  `Scan the functions directory, build dependency graph, and generate shell integration scripts in one step.`,
	RunE:  runSync,
}

var (
	syncForce bool
)

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.Flags().BoolVarP(&syncForce, "force", "f", false, "Force rescan even if cache is valid")
}

func runSync(cmd *cobra.Command, args []string) error {
	
	// Check if using a profile
	if profileName := viper.GetString("profile"); profileName != "" {
		ws, err := getWorkspaceForProfile(profileName)
		if err != nil {
			return fmt.Errorf("failed to load profile workspace: %w", err)
		}
		return runSyncWithWorkspace(ws)
	}

	// Check current profile from registry
	registry, err := profiles.NewRegistry()
	if err == nil && registry.Current != "" {
		ws, err := getWorkspaceForProfile(registry.Current)
		if err != nil {
			return fmt.Errorf("failed to load current profile workspace: %w", err)
		}
		return runSyncWithWorkspace(ws)
	}

	return fmt.Errorf("no active profile found. Use 'tx profile use <name>' to set one")
}

func runSyncWithWorkspace(ws *workspace.Workspace) error {
	return runSyncWithWorkspaceOptimized(ws, time.Now())
}

func runSyncWithWorkspaceOptimized(ws *workspace.Workspace, startTime time.Time) error {
	cacheManager := cache.NewManager(ws.CachePath())
	parser := parser.NewParser()

	var functions []*function.Function
	var fileHashes map[string]string
	var err error

	if !syncForce {
		// Check cache validity
		valid, err := cacheManager.IsCacheValidOptimized(ws.FunctionsPath(), []string{})
		if err == nil && valid {
			fmt.Println("Functions up to date, loading from cache")
			return generateFromCache(ws, cacheManager, startTime)
		}
	}

	// Step 2: Full sync with all optimizations
	fmt.Println("Scanning functions...")
	
	functions, fileHashes, err = parser.ParseDirectoryOptimized(ws.FunctionsPath())
	if err != nil {
		return fmt.Errorf("failed to parse functions: %w", err)
	}

	fmt.Printf("Found %d functions\n", len(functions))

	// Step 3: Build dependency graph
	engine := graph.NewEngine()
	if err := engine.BuildGraph(functions); err != nil {
		return fmt.Errorf("failed to build dependency graph: %w", err)
	}

	// Step 4: Get loading order
	var order []string
	for name := range engine.GetRegistry().Functions {
		order = append(order, name)
	}
	sort.Strings(order)

	// Step 5: Cache results (binary format)
	if err := cacheManager.SaveRegistryBinary(engine.GetRegistry(), fileHashes); err != nil {
		return fmt.Errorf("failed to save cache: %w", err)
	}

	// Step 6: Generate shell scripts
	fmt.Println("Generating shell scripts...")
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	txRoot := filepath.Join(home, ".local", "share", "tx")

	generator := shell.NewGenerator(txRoot)
	if err := generator.GenerateExports(engine.GetRegistry(), order); err != nil {
		return fmt.Errorf("failed to generate exports: %w", err)
	}

	fmt.Printf("Synced %d functions successfully\n", len(functions))
	fmt.Println("Functions ready to use in your shell")

	return nil
}

// runIncrementalSync - Docker-style incremental updates
func generateFromCache(ws *workspace.Workspace, cacheManager *cache.Manager, startTime time.Time) error {
	registry, _, err := cacheManager.LoadRegistryBinary()
	if err != nil {
		return fmt.Errorf("failed to load cached registry: %w", err)
	}

	if registry == nil {
		return fmt.Errorf("no cached registry found")
	}

	// Generate from cached data
	var order []string
	for name := range registry.Functions {
		order = append(order, name)
	}
	sort.Strings(order)

	// Generate shell scripts
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	txRoot := filepath.Join(home, ".local", "share", "tx")

	generator := shell.NewGenerator(txRoot)
	if err := generator.GenerateExports(registry, order); err != nil {
		return fmt.Errorf("failed to generate exports: %w", err)
	}

	fmt.Printf("Generated scripts for %d functions\n", len(registry.Functions))
	return nil
}


