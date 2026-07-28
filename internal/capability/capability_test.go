package capability

import (
	"context"
	"testing"

	"github.com/devforge/devforge/pkg/models"
	"github.com/stretchr/testify/assert"
)

type mockCapability struct {
	metadata Metadata
}

func (m *mockCapability) Metadata() Metadata {
	return m.metadata
}

func (m *mockCapability) Validate(ctx context.Context, params map[string]interface{}) error {
	return nil
}

func (m *mockCapability) Plan(ctx context.Context, params map[string]interface{}) (*models.TaskGraph, error) {
	return &models.TaskGraph{
		Tasks: []models.Task{
			{
				ID:         "task-1",
				Capability: m.metadata.ID,
				Status:     models.StatusPending,
			},
		},
	}, nil
}

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	assert.NotNil(t, r)
	assert.Empty(t, r.capabilities)
}

func TestRegisterCapability(t *testing.T) {
	r := NewRegistry()

	cap := &mockCapability{
		metadata: Metadata{
			ID:       "ADD_FIELD",
			Name:     "Add Field",
			Category: CategoryData,
		},
	}

	err := r.Register(cap)
	assert.NoError(t, err)
}

func TestGetCapability(t *testing.T) {
	r := NewRegistry()

	cap := &mockCapability{
		metadata: Metadata{
			ID:       "ADD_FIELD",
			Name:     "Add Field",
			Category: CategoryData,
		},
	}

	r.Register(cap)

	found, err := r.Get("ADD_FIELD")
	assert.NoError(t, err)
	assert.NotNil(t, found)
}

func TestGetCapabilityNotFound(t *testing.T) {
	r := NewRegistry()

	_, err := r.Get("NONEXISTENT")
	assert.Error(t, err)
}

func TestListCapabilities(t *testing.T) {
	r := NewRegistry()

	r.Register(&mockCapability{metadata: Metadata{ID: "CAP1", Category: CategoryData}})
	r.Register(&mockCapability{metadata: Metadata{ID: "CAP2", Category: CategoryStructural}})

	list := r.List()
	assert.Len(t, list, 2)
}

func TestListByCategory(t *testing.T) {
	r := NewRegistry()

	r.Register(&mockCapability{metadata: Metadata{ID: "CAP1", Category: CategoryData}})
	r.Register(&mockCapability{metadata: Metadata{ID: "CAP2", Category: CategoryData}})
	r.Register(&mockCapability{metadata: Metadata{ID: "CAP3", Category: CategoryStructural}})

	dataCaps := r.ListByCategory(CategoryData)
	assert.Len(t, dataCaps, 2)
}
