package analyzer

import (
	"context"
	"fmt"
	"sync"

	"github.com/devforge/devforge/internal/core"
)

type Rule interface {
	Name() string
	Validate(ctx context.Context, diff *core.UnifiedDiff) (*RuleResult, error)
}

type RuleResult struct {
	Passed  bool
	Message string
}

type Registry struct {
	mu    sync.RWMutex
	rules []Rule
}

func NewRegistry() *Registry {
	return &Registry{
		rules: make([]Rule, 0),
	}
}

func (r *Registry) Register(rule Rule) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rules = append(r.rules, rule)
}

func (r *Registry) List() []Rule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.rules
}

type Analyzer struct {
	registry *Registry
}

func NewAnalyzer(registry *Registry) *Analyzer {
	return &Analyzer{
		registry: registry,
	}
}

func (a *Analyzer) Analyze(ctx context.Context, diff *core.UnifiedDiff) (*core.AnalysisResult, error) {
	result := &core.AnalysisResult{
		Valid:    true,
		Errors:   make([]string, 0),
		Warnings: make([]string, 0),
	}

	rules := a.registry.List()
	for _, rule := range rules {
		ruleResult, err := rule.Validate(ctx, diff)
		if err != nil {
			return nil, fmt.Errorf("rule %s failed: %w", rule.Name(), err)
		}

		if !ruleResult.Passed {
			result.Valid = false
			result.Errors = append(result.Errors, ruleResult.Message)
		}
	}

	return result, nil
}
