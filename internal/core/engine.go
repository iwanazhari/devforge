package core

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/devforge/devforge/pkg/models"
)

type Engine struct {
	parser    Parser
	planner   Planner
	generator Generator
	analyzer  Analyzer
	applier   Applier

	mu       sync.RWMutex
	running  bool
	execution *models.Execution
}

func NewEngine(parser Parser, planner Planner, generator Generator, analyzer Analyzer, applier Applier) *Engine {
	return &Engine{
		parser:    parser,
		planner:   planner,
		generator: generator,
		analyzer:  analyzer,
		applier:   applier,
	}
}

func (e *Engine) Execute(ctx context.Context, capability models.CapabilityID, params map[string]interface{}) (*models.Execution, error) {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return nil, fmt.Errorf("engine is already running")
	}
	e.running = true
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		e.running = false
		e.mu.Unlock()
	}()

	execution := &models.Execution{
		ID:         models.ExecutionID(fmt.Sprintf("exec-%d", time.Now().UnixNano())),
		Capability: capability,
		Status:     models.StatusRunning,
		StartTime:  time.Now(),
	}
	e.execution = execution

	slog.Info("execution started",
		"execution_id", execution.ID,
		"capability", capability,
	)

	taskGraph, err := e.planner.Plan(ctx, capability, params)
	if err != nil {
		execution.Status = models.StatusFailed
		execution.Error = err
		execution.EndTime = time.Now()
		slog.Error("planning failed", "error", err)
		return execution, fmt.Errorf("planning failed: %w", err)
	}

	diff, err := e.generator.Generate(ctx, taskGraph)
	if err != nil {
		execution.Status = models.StatusFailed
		execution.Error = err
		execution.EndTime = time.Now()
		slog.Error("generation failed", "error", err)
		return execution, fmt.Errorf("generation failed: %w", err)
	}

	analysis, err := e.analyzer.Analyze(ctx, diff)
	if err != nil {
		execution.Status = models.StatusFailed
		execution.Error = err
		execution.EndTime = time.Now()
		slog.Error("analysis failed", "error", err)
		return execution, fmt.Errorf("analysis failed: %w", err)
	}

	if !analysis.Valid {
		execution.Status = models.StatusFailed
		execution.Error = fmt.Errorf("analysis failed: %v", analysis.Errors)
		execution.EndTime = time.Now()
		slog.Error("analysis validation failed", "errors", analysis.Errors)
		return execution, fmt.Errorf("analysis validation failed")
	}

	execution.Status = models.StatusCompleted
	execution.EndTime = time.Now()
	slog.Info("execution completed",
		"execution_id", execution.ID,
		"duration", execution.EndTime.Sub(execution.StartTime),
	)

	return execution, nil
}

func (e *Engine) GetExecution() *models.Execution {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.execution
}
