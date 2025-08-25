package graph

import (
	"fmt"
	"sort"

	"tx/pkg/function"
)

type Engine struct {
	registry *function.Registry
}

func NewEngine() *Engine {
	return &Engine{
		registry: function.NewRegistry(),
	}
}

func (e *Engine) BuildGraph(functions []*function.Function) error {
	e.registry = function.NewRegistry()

	for _, fn := range functions {
		e.registry.AddFunction(fn)
	}

	if err := e.validateGraph(); err != nil {
		return fmt.Errorf("graph validation failed: %w", err)
	}

	return nil
}

func (e *Engine) GetRegistry() *function.Registry {
	return e.registry
}

func (e *Engine) GetAffected(changedFunctions []string) []string {
	return e.registry.GetAffected(changedFunctions)
}

func (e *Engine) GetTopologicalOrder() ([]string, error) {
	visited := make(map[string]bool)
	tempVisited := make(map[string]bool)
	var result []string

	var visit func(string) error
	visit = func(name string) error {
		if tempVisited[name] {
			return fmt.Errorf("circular dependency detected involving function: %s", name)
		}
		if visited[name] {
			return nil
		}

		tempVisited[name] = true

		if deps, exists := e.registry.Graph.Nodes[name]; exists {
			for _, dep := range deps {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}

		tempVisited[name] = false
		visited[name] = true
		result = append([]string{name}, result...)

		return nil
	}

	functionNames := make([]string, 0, len(e.registry.Functions))
	for name := range e.registry.Functions {
		functionNames = append(functionNames, name)
	}
	sort.Strings(functionNames)

	for _, name := range functionNames {
		if !visited[name] {
			if err := visit(name); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

func (e *Engine) validateGraph() error {
	for fnName, deps := range e.registry.Graph.Nodes {
		for _, dep := range deps {
			if _, exists := e.registry.Functions[dep]; !exists {
				return fmt.Errorf("function %s depends on undefined function: %s", fnName, dep)
			}
		}
	}

	_, err := e.GetTopologicalOrder()
	return err
}

func (e *Engine) GetDependencyChain(functionName string) []string {
	visited := make(map[string]bool)
	var chain []string

	var visit func(string)
	visit = func(name string) {
		if visited[name] {
			return
		}
		visited[name] = true

		if deps, exists := e.registry.Graph.Nodes[name]; exists {
			for _, dep := range deps {
				visit(dep)
			}
		}

		chain = append(chain, name)
	}

	visit(functionName)
	return chain
}
