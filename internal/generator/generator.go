package generator

import (
	"context"
	"fmt"
	"sync"

	"github.com/devforge/devforge/internal/core"
	"github.com/devforge/devforge/pkg/models"
)

type Generator interface {
	Generate(ctx context.Context, taskGraph *models.TaskGraph) (*core.UnifiedDiff, error)
}

type Registry struct {
	mu         sync.RWMutex
	generators map[string]Generator
}

func NewRegistry() *Registry {
	return &Registry{
		generators: make(map[string]Generator),
	}
}

func (r *Registry) Register(name string, gen Generator) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.generators[name] = gen
}

func (r *Registry) Get(name string) (Generator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	gen, exists := r.generators[name]
	if !exists {
		return nil, fmt.Errorf("generator %s not found", name)
	}
	return gen, nil
}

type DefaultGenerator struct{}

func NewDefaultGenerator() *DefaultGenerator {
	return &DefaultGenerator{}
}

func (g *DefaultGenerator) Generate(ctx context.Context, taskGraph *models.TaskGraph) (*core.UnifiedDiff, error) {
	diff := &core.UnifiedDiff{
		Files: make([]core.FileDiff, 0),
	}

	for _, task := range taskGraph.Tasks {
		if err := g.generateTask(ctx, &task, diff); err != nil {
			return nil, fmt.Errorf("failed to generate task %s: %w", task.ID, err)
		}
	}

	return diff, nil
}

func (g *DefaultGenerator) generateTask(ctx context.Context, task *models.Task, diff *core.UnifiedDiff) error {
	return nil
}
