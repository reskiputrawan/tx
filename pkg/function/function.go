package function

import (
	"time"
)

type Function struct {
	Name         string            `json:"name"`
	Path         string            `json:"path"`
	Category     string            `json:"category"`
	Dependencies []string          `json:"dependencies"`
	Description  string            `json:"description"`
	Metadata     map[string]string `json:"metadata"`
	ModTime      time.Time         `json:"modTime"`
	Content      string            `json:"-"`
}

type Registry struct {
	Functions map[string]*Function `json:"functions"`
	Graph     *DependencyGraph     `json:"graph"`
}

type DependencyGraph struct {
	Nodes map[string][]string `json:"nodes"`
}

func NewRegistry() *Registry {
	return &Registry{
		Functions: make(map[string]*Function),
		Graph: &DependencyGraph{
			Nodes: make(map[string][]string),
		},
	}
}

func (r *Registry) AddFunction(fn *Function) {
	r.Functions[fn.Name] = fn
	r.Graph.Nodes[fn.Name] = fn.Dependencies
}

func (r *Registry) GetFunction(name string) (*Function, bool) {
	fn, exists := r.Functions[name]
	return fn, exists
}

func (r *Registry) GetDependents(name string) []string {
	var dependents []string
	for fnName, deps := range r.Graph.Nodes {
		for _, dep := range deps {
			if dep == name {
				dependents = append(dependents, fnName)
				break
			}
		}
	}
	return dependents
}

func (r *Registry) GetAffected(changed []string) []string {
	affected := make(map[string]bool)

	var visit func(string)
	visit = func(name string) {
		if affected[name] {
			return
		}
		affected[name] = true

		for _, dependent := range r.GetDependents(name) {
			visit(dependent)
		}
	}

	for _, name := range changed {
		visit(name)
	}

	var result []string
	for name := range affected {
		result = append(result, name)
	}
	return result
}
