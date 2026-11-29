// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
	"sync"
)

// CancelRegistry связывает JSON-RPC id с cancel функциями.
type CancelRegistry struct {
	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

// NewCancelRegistry создаёт реестр.
func NewCancelRegistry() (registry *CancelRegistry) {

	return &CancelRegistry{cancels: map[string]context.CancelFunc{}}
}

// Track регистрирует cancel для id.
func (r *CancelRegistry) Track(id json.RawMessage, cancel context.CancelFunc) {

	if r == nil || cancel == nil || len(id) == 0 {
		return
	}
	r.mu.Lock()
	r.cancels[string(id)] = cancel
	r.mu.Unlock()
}

// Untrack снимает регистрацию.
func (r *CancelRegistry) Untrack(id json.RawMessage) {

	if r == nil || len(id) == 0 {
		return
	}
	r.mu.Lock()
	delete(r.cancels, string(id))
	r.mu.Unlock()
}

// Cancel отменяет request по id.
func (r *CancelRegistry) Cancel(id json.RawMessage) (found bool) {

	if r == nil || len(id) == 0 {
		return false
	}
	r.mu.Lock()
	cancel, found := r.cancels[string(id)]
	if found {
		delete(r.cancels, string(id))
	}
	r.mu.Unlock()
	if found && cancel != nil {
		cancel()
	}
	return found
}
