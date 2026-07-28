package plugin

import (
	"context"
	"fmt"
	"plugin"
	"sync"
)

type Loader struct {
	mu      sync.RWMutex
	plugins map[PluginID]*LoadedPlugin
}

type LoadedPlugin struct {
	Plugin   Plugin
	Source   *plugin.Plugin
	State    PluginState
	FilePath string
}

func NewLoader() *Loader {
	return &Loader{
		plugins: make(map[PluginID]*LoadedPlugin),
	}
}

func (l *Loader) Load(ctx context.Context, filePath string) (Plugin, error) {
	p, err := plugin.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin %s: %w", filePath, err)
	}

	symPlugin, err := p.Lookup("Plugin")
	if err != nil {
		return nil, fmt.Errorf("failed to lookup Plugin symbol: %w", err)
	}

	plug, ok := symPlugin.(Plugin)
	if !ok {
		return nil, fmt.Errorf("plugin does not implement Plugin interface")
	}

	if err := plug.Load(ctx); err != nil {
		return nil, fmt.Errorf("failed to load plugin: %w", err)
	}

	manifest := plug.Manifest()

	l.mu.Lock()
	l.plugins[manifest.ID] = &LoadedPlugin{
		Plugin:   plug,
		Source:   p,
		State:    StateLoaded,
		FilePath: filePath,
	}
	l.mu.Unlock()

	return plug, nil
}

func (l *Loader) Unload(ctx context.Context, id PluginID) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	loaded, exists := l.plugins[id]
	if !exists {
		return fmt.Errorf("plugin %s not found", id)
	}

	if err := loaded.Plugin.Unload(ctx); err != nil {
		return fmt.Errorf("failed to unload plugin: %w", err)
	}

	delete(l.plugins, id)
	return nil
}

func (l *Loader) Get(id PluginID) (Plugin, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	loaded, exists := l.plugins[id]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", id)
	}

	return loaded.Plugin, nil
}

func (l *Loader) List() []PluginID {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var ids []PluginID
	for id := range l.plugins {
		ids = append(ids, id)
	}
	return ids
}
