package graph

import (
	"os"
	"path/filepath"
	"time"
)

type AffectedAnalyzer struct {
	engine       *Engine
	lastScanTime time.Time
}

func NewAffectedAnalyzer(engine *Engine) *AffectedAnalyzer {
	return &AffectedAnalyzer{
		engine: engine,
	}
}

func (a *AffectedAnalyzer) AnalyzeChanges(functionsDir string) ([]string, error) {
	var changedFunctions []string

	err := filepath.Walk(functionsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".sh" {
			if info.ModTime().After(a.lastScanTime) {
				functions := a.getFunctionsFromFile(path)
				changedFunctions = append(changedFunctions, functions...)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	a.lastScanTime = time.Now()
	return a.engine.GetAffected(changedFunctions), nil
}

func (a *AffectedAnalyzer) GetAffectedByFiles(changedFiles []string) ([]string, error) {
	var changedFunctions []string

	for _, file := range changedFiles {
		functions := a.getFunctionsFromFile(file)
		changedFunctions = append(changedFunctions, functions...)
	}

	return a.engine.GetAffected(changedFunctions), nil
}

func (a *AffectedAnalyzer) getFunctionsFromFile(filePath string) []string {
	var functions []string

	for name, fn := range a.engine.registry.Functions {
		if fn.Path == filePath {
			functions = append(functions, name)
		}
	}

	return functions
}

func (a *AffectedAnalyzer) SetLastScanTime(t time.Time) {
	a.lastScanTime = t
}
