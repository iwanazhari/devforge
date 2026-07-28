package capability

import (
	"context"
	"fmt"
	"sync"

	"github.com/devforge/devforge/pkg/models"
)

type CapabilityID = models.CapabilityID

type Capability interface {
	Metadata() Metadata
	Validate(ctx context.Context, params map[string]interface{}) error
	Plan(ctx context.Context, params map[string]interface{}) (*models.TaskGraph, error)
}

type Metadata struct {
	ID          CapabilityID
	Name        string
	Version     string
	Category    Category
	Description string
	Risk        RiskLevel
	Reversible  bool
	Languages   []string
}

type Category int

const (
	CategoryStructural Category = iota
	CategoryData
	CategoryAPI
	CategoryDatabase
	CategoryInfrastructure
	CategoryDocumentation
	CategoryTesting
	CategoryRefactoring
	CategorySecurity
)

type RiskLevel int

const (
	RiskLevelLow RiskLevel = iota
	RiskLevelMedium
	RiskLevelHigh
)

type Registry struct {
	mu           sync.RWMutex
	capabilities map[CapabilityID]Capability
}

func NewRegistry() *Registry {
	return &Registry{
		capabilities: make(map[CapabilityID]Capability),
	}
}

func (r *Registry) Register(cap Capability) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meta := cap.Metadata()
	if _, exists := r.capabilities[meta.ID]; exists {
		return fmt.Errorf("capability %s already registered", meta.ID)
	}

	r.capabilities[meta.ID] = cap
	return nil
}

func (r *Registry) Get(id CapabilityID) (Capability, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cap, exists := r.capabilities[id]
	if !exists {
		return nil, fmt.Errorf("capability %s not found", id)
	}
	return cap, nil
}

func (r *Registry) List() []Metadata {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var metas []Metadata
	for _, cap := range r.capabilities {
		metas = append(metas, cap.Metadata())
	}
	return metas
}

func (r *Registry) ListByCategory(category Category) []Metadata {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var metas []Metadata
	for _, cap := range r.capabilities {
		meta := cap.Metadata()
		if meta.Category == category {
			metas = append(metas, meta)
		}
	}
	return metas
}
