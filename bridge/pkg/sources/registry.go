// Package sources manages the registry of access sources
// (web accounts, API keys) and the selection strategy.
package sources

import (
	"errors"
	"sync"
)

type Kind string

const (
	KindWeb    Kind = "web"
	KindAPIKey Kind = "api_key"
	KindProxy  Kind = "proxy"
)

type Source struct {
	ID          string
	Kind        Kind
	Priority    int
	MaxInWindow int
	Healthy     bool
}

type Registry struct {
	mu      sync.Mutex
	sources []Source
	cursor  int
}

func New() *Registry { return &Registry{} }

func (r *Registry) Add(s Source) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sources = append(r.sources, s)
}

// Next returns the next healthy source using round-robin.
// TODO: support priority and least-loaded strategies.
func (r *Registry) Next() (Source, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.sources) == 0 {
		return Source{}, errors.New("sources: registry is empty")
	}
	for i := 0; i < len(r.sources); i++ {
		idx := (r.cursor + i) % len(r.sources)
		if r.sources[idx].Healthy {
			r.cursor = (idx + 1) % len(r.sources)
			return r.sources[idx], nil
		}
	}
	return Source{}, errors.New("sources: no healthy source")
}
