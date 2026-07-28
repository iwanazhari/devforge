package watcher

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
)

type Event struct {
	Type  EventType
	Path  string
	IsDir bool
}

type EventType int

const (
	EventCreate EventType = iota
	EventModify
	EventDelete
	EventRename
)

type Watcher struct {
	watcher    *fsnotify.Watcher
	directories []string
	callback   func(Event)
	mu         sync.RWMutex
	quit       chan struct{}
}

func New() (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create watcher: %w", err)
	}

	return &Watcher{
		watcher: w,
		quit:    make(chan struct{}),
	}, nil
}

func (w *Watcher) AddDirectory(dir string) error {
	return w.watcher.Add(dir)
}

func (w *Watcher) RemoveDirectory(dir string) error {
	return w.watcher.Remove(dir)
}

func (w *Watcher) SetCallback(callback func(Event)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.callback = callback
}

func (w *Watcher) Start() {
	go func() {
		for {
			select {
			case event, ok := <-w.watcher.Events:
				if !ok {
					return
				}

				eventType := w.mapEventType(event.Op)
				e := Event{
					Type:  eventType,
					Path:  event.Name,
					IsDir: w.isDirectory(event.Name),
				}

				w.mu.RLock()
				callback := w.callback
				w.mu.RUnlock()

				if callback != nil {
					callback(e)
				}

			case _, ok := <-w.watcher.Errors:
				if !ok {
					return
				}

			case <-w.quit:
				return
			}
		}
	}()
}

func (w *Watcher) Stop() {
	close(w.quit)
	w.watcher.Close()
}

func (w *Watcher) mapEventType(op fsnotify.Op) EventType {
	switch {
	case op&fsnotify.Create == fsnotify.Create:
		return EventCreate
	case op&fsnotify.Write == fsnotify.Write:
		return EventModify
	case op&fsnotify.Remove == fsnotify.Remove:
		return EventDelete
	case op&fsnotify.Rename == fsnotify.Rename:
		return EventRename
	default:
		return EventModify
	}
}

func (w *Watcher) isDirectory(path string) bool {
	ext := filepath.Ext(path)
	return ext == ""
}
