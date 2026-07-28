package core

import (
	"context"
	"testing"

	"github.com/devforge/devforge/pkg/models"
	"github.com/stretchr/testify/assert"
)

type mockPlanner struct{}

func (m *mockPlanner) Plan(ctx context.Context, capability models.CapabilityID, params map[string]interface{}) (*models.TaskGraph, error) {
	return &models.TaskGraph{
		Tasks: []models.Task{
			{
				ID:          "task-1",
				Capability:  capability,
				Status:      models.StatusPending,
				Dependencies: []models.TaskID{},
			},
		},
	}, nil
}

type mockGenerator struct{}

func (m *mockGenerator) Generate(ctx context.Context, taskGraph *models.TaskGraph) (*UnifiedDiff, error) {
	return &UnifiedDiff{
		Files: []FileDiff{
			{
				Path:    "test.go",
				Content: "package main",
				Op:      DiffOpAdd,
			},
		},
	}, nil
}

type mockAnalyzer struct{}

func (m *mockAnalyzer) Analyze(ctx context.Context, diff *UnifiedDiff) (*AnalysisResult, error) {
	return &AnalysisResult{
		Valid: true,
	}, nil
}

type mockParser struct{}

func (m *mockParser) Parse(ctx context.Context, filePath string) (*IR, error) {
	return &IR{
		FilePath: filePath,
	}, nil
}

type mockApplier struct{}

func (m *mockApplier) Apply(ctx context.Context, diff *UnifiedDiff, approval *Approval) (*ApplyResult, error) {
	return &ApplyResult{
		Success: true,
	}, nil
}

func TestEngineExecute(t *testing.T) {
	engine := NewEngine(
		&mockParser{},
		&mockPlanner{},
		&mockGenerator{},
		&mockAnalyzer{},
		&mockApplier{},
	)

	ctx := context.Background()
	execution, err := engine.Execute(ctx, "ADD_FIELD", map[string]interface{}{
		"entity": "User",
		"field":  "email",
	})

	assert.NoError(t, err)
	assert.NotNil(t, execution)
	assert.Equal(t, models.StatusCompleted, execution.Status)
}

func TestEngineMultipleExecution(t *testing.T) {
	engine := NewEngine(
		&mockParser{},
		&mockPlanner{},
		&mockGenerator{},
		&mockAnalyzer{},
		&mockApplier{},
	)

	ctx := context.Background()

	exec1, err := engine.Execute(ctx, "ADD_FIELD", map[string]interface{}{})
	assert.NoError(t, err)
	assert.NotNil(t, exec1)

	exec2, err := engine.Execute(ctx, "REMOVE_FIELD", map[string]interface{}{})
	assert.NoError(t, err)
	assert.NotNil(t, exec2)
}
