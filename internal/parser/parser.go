package parser

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"tx/pkg/function"
)

// OptimizedParser implements all verified performance optimizations
type Parser struct {
	exportPattern *regexp.Regexp
	funcPattern   *regexp.Regexp
}

// FileResult contains both parsing and hashing results
type FileResult struct {
	Functions []*function.Function
	Hash      string
	Error     error
	FilePath  string
}

// Skip paths like Git, Docker, NPM do
var skipPaths = []string{
	".git", "node_modules", ".cache", "vendor", "__pycache__",
	".DS_Store", ".vscode", ".idea", "target", "dist", "build",
}

func NewParser() *Parser {
	return &Parser{
		exportPattern: regexp.MustCompile(`@tx:export(?:\s+(\w+)(?:\s+(.*))?)?`),
		funcPattern:   regexp.MustCompile(`^(\w+)\s*\(\s*\)\s*\{`),
	}
}

// ParseDirectoryOptimized - Single pass with parallel processing
func (p *Parser) ParseDirectory(dir string) ([]*function.Function, error) {
	functions, _, err := p.ParseDirectoryOptimized(dir)
	return functions, err
}

func (p *Parser) ParseDirectoryOptimized(dir string) ([]*function.Function, map[string]string, error) {
	// Step 1: Find all eligible files (with smart filtering)
	files, err := p.findEligibleFiles(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to find files: %w", err)
	}

	if len(files) == 0 {
		return []*function.Function{}, map[string]string{}, nil
	}

	// Step 2: Process files in parallel
	return p.processFilesParallel(dir, files)
}

// findEligibleFiles with smart filtering
func (p *Parser) findEligibleFiles(dir string) ([]string, error) {
	var files []string
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-shell files
		if info.IsDir() || !strings.HasSuffix(path, ".sh") {
			return nil
		}

		// Smart filtering - skip system paths
		if p.shouldSkipPath(path) {
			return nil
		}

		files = append(files, path)
		return nil
	})

	return files, err
}

// shouldSkipPath implements NPM/Git-style filtering
func (p *Parser) shouldSkipPath(path string) bool {
	for _, skip := range skipPaths {
		if strings.Contains(path, skip) {
			return true
		}
	}
	return false
}

// processFilesParallel - Webpack-style worker pool
func (p *Parser) processFilesParallel(baseDir string, files []string) ([]*function.Function, map[string]string, error) {
	numWorkers := runtime.NumCPU()
	if numWorkers > len(files) {
		numWorkers = len(files)
	}

	jobs := make(chan string, len(files))
	results := make(chan FileResult, len(files))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range jobs {
				functions, hash, err := p.ParseFileWithHash(filePath)
				results <- FileResult{
					Functions: functions,
					Hash:      hash,
					Error:     err,
					FilePath:  filePath,
				}
			}
		}()
	}

	// Send jobs
	for _, file := range files {
		jobs <- file
	}
	close(jobs)

	// Wait for completion
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var allFunctions []*function.Function
	hashes := make(map[string]string)

	for result := range results {
		if result.Error != nil {
			return nil, nil, fmt.Errorf("error parsing %s: %w", result.FilePath, result.Error)
		}

		allFunctions = append(allFunctions, result.Functions...)
		
		// Calculate relative path for hash map
		relPath, err := filepath.Rel(baseDir, result.FilePath)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get relative path: %w", err)
		}
		hashes[relPath] = result.Hash
	}

	return allFunctions, hashes, nil
}

// ParseFileWithHash - Single operation for parsing and hashing (exported)
func (p *Parser) ParseFileWithHash(filePath string) ([]*function.Function, string, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, "", err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, "", err
	}

	// Calculate content hash (better than size+modtime)
	hasher := sha256.New()
	hasher.Write(content)
	hash := fmt.Sprintf("%x", hasher.Sum(nil))[:16] // First 16 chars for efficiency

	// Parse functions (reuse existing logic)
	functions, err := p.parseContent(filePath, info, content)
	if err != nil {
		return nil, "", err
	}

	return functions, hash, nil
}

// parseContent - Extracted parsing logic (thread-safe)
func (p *Parser) parseContent(filePath string, info os.FileInfo, content []byte) ([]*function.Function, error) {
	var functions []*function.Function
	lines := strings.Split(string(content), "\n")

	// Track which functions have @tx:export annotations
	exportedFunctions := make(map[string]string)

	// First pass: find @tx:export annotations
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if matches := p.exportPattern.FindStringSubmatch(line); matches != nil {
			if len(matches) > 1 && matches[1] != "" {
				// Format: @tx:export function_name [description]
				funcName := matches[1]
				description := ""
				if len(matches) > 2 && matches[2] != "" {
					description = strings.TrimSpace(matches[2])
				}
				exportedFunctions[funcName] = description
			} else {
				// Format: @tx:export (standalone)
				description := ""
				funcName := ""
				
				// Check next line for description
				if i+1 < len(lines) {
					nextLine := strings.TrimSpace(lines[i+1])
					if strings.HasPrefix(nextLine, "#") {
						description = strings.TrimSpace(strings.TrimPrefix(nextLine, "#"))
					}
				}
				
				// Look for function definition in next few lines
				for j := i + 1; j < len(lines) && j < i+5; j++ {
					funcLine := strings.TrimSpace(lines[j])
					if funcMatches := p.funcPattern.FindStringSubmatch(funcLine); funcMatches != nil {
						funcName = funcMatches[1]
						break
					}
				}
				
				if funcName != "" {
					exportedFunctions[funcName] = description
				}
			}
		}
	}

	// Second pass: find all function definitions
	for lineNum, line := range lines {
		line = strings.TrimSpace(line)

		if matches := p.funcPattern.FindStringSubmatch(line); matches != nil {
			funcName := matches[1]

			// Skip if it's a bash builtin or common command
			if p.isBuiltinFunction(funcName) {
				continue
			}

			description := ""
			if desc, hasExport := exportedFunctions[funcName]; hasExport {
				description = desc
			}

			fn := &function.Function{
				Name:         funcName,
				Path:         filePath,
				Category:     p.getCategoryFromPath(filePath),
				Dependencies: []string{}, // Simplified: no dependencies
				Description:  description,
				Metadata:     make(map[string]string),
				ModTime:      info.ModTime(),
				Content:      string(content),
			}

			fn.Metadata["line"] = fmt.Sprintf("%d", lineNum+1)
			functions = append(functions, fn)
		}
	}

	return functions, nil
}

// Git-style incremental change detection
func (p *Parser) GetChangedFiles(dir string, lastHashes map[string]string) ([]string, error) {
	var changed []string
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || !strings.HasSuffix(path, ".sh") || p.shouldSkipPath(path) {
			return nil
		}

		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		// Check if file is new or modified
		lastHash, exists := lastHashes[relPath]
		if !exists {
			// New file
			changed = append(changed, path)
			return nil
		}

		// Check if content changed (quick modtime check first)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		hasher := sha256.New()
		hasher.Write(content)
		currentHash := fmt.Sprintf("%x", hasher.Sum(nil))[:16]

		if currentHash != lastHash {
			changed = append(changed, path)
		}

		return nil
	})

	return changed, err
}

// Reuse existing helper methods
func (p *Parser) getCategoryFromPath(filePath string) string {
	dir := filepath.Dir(filePath)
	parts := strings.Split(dir, string(filepath.Separator))
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "default"
}

func (p *Parser) isBuiltinFunction(name string) bool {
	if len(name) == 0 {
		return true
	}

	builtins := map[string]bool{
		"echo": true, "printf": true, "read": true, "cd": true, "pwd": true,
		"ls": true, "cp": true, "mv": true, "rm": true, "mkdir": true,
		"grep": true, "awk": true, "sed": true, "sort": true, "uniq": true,
		"cat": true, "head": true, "tail": true, "find": true, "which": true,
		"test": true, "export": true, "source": true, "return": true,
		"local": true, "declare": true, "set": true, "unset": true,
	}

	return builtins[name] || !regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`).MatchString(name)
}