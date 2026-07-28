package plugin

import (
	"context"
	"fmt"
	"sync"
)

type PluginID string

type PluginState int

const (
	StateDiscovered PluginState = iota
	StateValidated
	StateLoaded
	StateRegistered
	StateActivated
	StateReady
	StateDeactivated
	StateUnloaded
)

type Manifest struct {
	ID            PluginID
	Name          string
	Version       string
	Author        string
	Description   string
	Compatibility string
	Dependencies  []PluginID
}

type Plugin interface {
	Manifest() Manifest
	Load(ctx context.Context) error
	Register(ctx context.Context) error
	Activate(ctx context.Context) error
	Deactivate(ctx context.Context) error
	Unload(ctx context.Context) error
}

type Registry struct {
	mu      sync.RWMutex
	plugins map[PluginID]*PluginEntry
}

type PluginEntry struct {
	Plugin Plugin
	State  PluginState
}

func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[PluginID]*PluginEntry),
	}
}

func (r *Registry) Register(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	manifest := plugin.Manifest()
	if _, exists := r.plugins[manifest.ID]; exists {
		return fmt.Errorf("plugin %s already registered", manifest.ID)
	}

	r.plugins[manifest.ID] = &PluginEntry{
		Plugin: plugin,
		State:  StateDiscovered,
	}
	return nil
}

func (r *Registry) Get(id PluginID) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, exists := r.plugins[id]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", id)
	}
	return entry.Plugin, nil
}

func (r *Registry) List() []Manifest {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var manifests []Manifest
	for _, entry := range r.plugins {
		manifests = append(manifests, entry.Plugin.Manifest())
	}
	return manifests
}

func (r *Registry) Activate(ctx context.Context, id PluginID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[id]
	if !exists {
		return fmt.Errorf("plugin %s not found", id)
	}

	if entry.State != StateRegistered {
		return fmt.Errorf("plugin %s is not in registered state", id)
	}

	if err := entry.Plugin.Activate(ctx); err != nil {
		return fmt.Errorf("failed to activate plugin %s: %w", id, err)
	}

	entry.State = StateActivated
	return nil
}

func (r *Registry) Deactivate(ctx context.Context, id PluginID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[id]
	if !exists {
		return fmt.Errorf("plugin %s not found", id)
	}

	if entry.State != StateActivated && entry.State != StateReady {
		return fmt.Errorf("plugin %s is not in activated state", id)
	}

	if err := entry.Plugin.Deactivate(ctx); err != nil {
		return fmt.Errorf("failed to deactivate plugin %s: %w", id, err)
	}

	entry.State = StateDeactivated
	return nil
}
