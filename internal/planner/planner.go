package planner

import (
	"context"
	"fmt"
	"sync"

	"github.com/devforge/devforge/internal/capability"
	"github.com/devforge/devforge/pkg/models"
)

type Planner struct {
	mu         sync.RWMutex
	capabilities *capability.Registry
}

func NewPlanner(capabilities *capability.Registry) *Planner {
	return &Planner{
		capabilities: capabilities,
	}
}

func (p *Planner) Plan(ctx context.Context, capID models.CapabilityID, params map[string]interface{}) (*models.TaskGraph, error) {
	cap, err := p.capabilities.Get(capID)
	if err != nil {
		return nil, fmt.Errorf("capability not found: %w", err)
	}

	if err := cap.Validate(ctx, params); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	taskGraph, err := cap.Plan(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("planning failed: %w", err)
	}

	return taskGraph, nil
}
