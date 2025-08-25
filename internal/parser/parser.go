package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"tx/pkg/function"
)

type Parser struct {
	exportPattern *regexp.Regexp
	funcPattern   *regexp.Regexp
}

func NewParser() *Parser {
	return &Parser{
		exportPattern: regexp.MustCompile(`@tx:export(?:\s+(\w+)(?:\s+(.*))?)?`),
		funcPattern:   regexp.MustCompile(`^(\w+)\s*\(\s*\)\s*\{`),
	}
}

func (p *Parser) ParseDirectory(dir string) ([]*function.Function, error) {
	var functions []*function.Function

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !strings.HasSuffix(path, ".sh") {
			return nil
		}

		funcs, err := p.ParseFile(path)
		if err != nil {
			return fmt.Errorf("error parsing %s: %w", path, err)
		}

		functions = append(functions, funcs...)
		return nil
	})

	return functions, err
}

func (p *Parser) ParseFile(filePath string) ([]*function.Function, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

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
				// Look for description on next line and function on subsequent lines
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

func (p *Parser) extractDependencies(content string) []string {
	// Simplified: no dependency analysis, just return empty slice
	// Functions will be loaded alphabetically
	return []string{}
}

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
