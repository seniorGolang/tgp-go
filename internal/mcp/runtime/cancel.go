// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
	"sync"
)

type CancelRegistry struct {
	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

func NewCancelRegistry() (registry *CancelRegistry) {

	return &CancelRegistry{cancels: map[string]context.CancelFunc{}}
}

func (r *CancelRegistry) Track(scope string, id json.RawMessage, cancel context.CancelFunc) {

	if r == nil || cancel == nil || len(id) == 0 {
		return
	}
	r.mu.Lock()
	r.cancels[registryKey(scope, id)] = cancel
	r.mu.Unlock()
}

func (r *CancelRegistry) Untrack(scope string, id json.RawMessage) {

	if r == nil || len(id) == 0 {
		return
	}
	r.mu.Lock()
	delete(r.cancels, registryKey(scope, id))
	r.mu.Unlock()
}

func (r *CancelRegistry) Cancel(scope string, id json.RawMessage) (found bool) {

	if r == nil || len(id) == 0 {
		return false
	}
	r.mu.Lock()
	cancel, found := r.cancels[registryKey(scope, id)]
	if found {
		delete(r.cancels, registryKey(scope, id))
	}
	r.mu.Unlock()
	if found && cancel != nil {
		cancel()
	}
	return found
}
