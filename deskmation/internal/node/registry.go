package node

import (
	"fmt"
	"sync"
)

// Registry quản lý danh mục tất cả node có thể dùng
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]NodeHandler
}

var defaultRegistry = &Registry{
	handlers: make(map[string]NodeHandler),
}

// DefaultRegistry trả về singleton registry
func DefaultRegistry() *Registry {
	return defaultRegistry
}

// Register đăng ký một node handler vào default registry
func Register(handler NodeHandler) {
	defaultRegistry.Register(handler)
}

// Register đăng ký một node handler
func (r *Registry) Register(handler NodeHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	desc := handler.Descriptor()
	r.handlers[desc.Type] = handler
}

// Get lấy node handler theo type
func (r *Registry) Get(nodeType string) (NodeHandler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	handler, ok := r.handlers[nodeType]
	if !ok {
		return nil, fmt.Errorf("node type '%s' is not registered", nodeType)
	}
	return handler, nil
}

// ListDescriptors danh sách tất cả node có sẵn cho UI
func (r *Registry) ListDescriptors() []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]NodeDescriptor, 0, len(r.handlers))
	for _, h := range r.handlers {
		list = append(list, h.Descriptor())
	}
	return list
}
