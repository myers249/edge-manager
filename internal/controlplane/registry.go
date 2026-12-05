package controlplane

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"time"
)

var (
	ErrMissingID = errors.New("Cannot register Node with empty id")
	ErrUnknownID = errors.New("Requested ID not found")
)

type Registry struct {
	mu    sync.RWMutex
	nodes map[string]Node
}

func NewRegistry() *Registry {
	return &Registry{
		nodes: make(map[string]Node),
	}
}

func (r *Registry) Get(id string) (Node, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	node, ok := r.nodes[id]
	if !ok {
		return Node{}, ErrUnknownID
	}

	return node, nil
}

func (r *Registry) Register(node Node) error {
	if node.ID == "" {
		return ErrMissingID
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	node.Status = NodeOnline
	node.LastHeartbeat = time.Now()
	r.nodes[node.ID] = node
	return nil
}

func (r *Registry) UpdateHeartbeat(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[id]
	if !ok {
		return ErrUnknownID
	}
	node.LastHeartbeat = time.Now()
	if node.Status != NodeDisconnected {
		node.Status = NodeOnline
	}
	r.nodes[id] = node
	return nil
}

func (r *Registry) MarkUnreachable(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[id]
	if !ok {
		return ErrUnknownID
	}
	node.Status = NodeUnreachable
	r.nodes[id] = node
	return nil
}

func (r *Registry) MarkDisconnected(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[id]
	if !ok {
		return ErrUnknownID
	}
	node.Status = NodeDisconnected
	r.nodes[id] = node
	return nil
}

func (r *Registry) GetAll() []Node {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Collect(maps.Values(r.nodes))
}

func (r *Registry) MarkUnreachableIfStale(id string, cutoff time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.nodes[id]
	if !ok {
		return ErrUnknownID
	}
	if node.Status == NodeOnline && node.LastHeartbeat.Before(cutoff) {
		node.Status = NodeUnreachable
		r.nodes[id] = node
	}
	return nil
}
