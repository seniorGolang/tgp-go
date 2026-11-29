// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// TaskStore — контракт durable storage для Tasks extension (подключается через EnableTasks / WithTaskStore).
type TaskStore interface {
	Put(ctx context.Context, task Task) (err error)
	Get(ctx context.Context, taskID string) (task Task, err error)
	Update(ctx context.Context, taskID string, apply func(task *Task) error) (task Task, err error)
}

// MemoryTaskStore — in-process store для tasks.
type MemoryTaskStore struct {
	mu    sync.RWMutex
	items map[string]Task
}

// NewMemoryTaskStore создаёт MemoryTaskStore.
func NewMemoryTaskStore() (store *MemoryTaskStore) {

	return &MemoryTaskStore{items: map[string]Task{}}
}

// Put сохраняет task.
func (s *MemoryTaskStore) Put(ctx context.Context, task Task) (err error) {

	_ = ctx
	if task.TaskID == "" {
		return InvalidParams("taskId is required", nil)
	}
	s.mu.Lock()
	s.items[task.TaskID] = task
	s.mu.Unlock()
	return nil
}

// Get возвращает task.
func (s *MemoryTaskStore) Get(ctx context.Context, taskID string) (task Task, err error) {

	_ = ctx
	s.mu.RLock()
	item, ok := s.items[taskID]
	s.mu.RUnlock()
	if !ok {
		err = InvalidParams("unknown taskId", nil)
		return
	}
	task = item
	return
}

// Update атомарно изменяет task.
func (s *MemoryTaskStore) Update(ctx context.Context, taskID string, apply func(task *Task) error) (task Task, err error) {

	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[taskID]
	if !ok {
		err = InvalidParams("unknown taskId", nil)
		return
	}
	if err = apply(&item); err != nil {
		return
	}
	item.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	s.items[taskID] = item
	task = item
	return
}

// NewTaskID генерирует непредсказуемый taskId.
func NewTaskID() (taskID string, err error) {

	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return
	}
	taskID = hex.EncodeToString(raw)
	return
}

// NewWorkingTask создаёт task со статусом working.
func NewWorkingTask(ttlMs *int64, pollIntervalMs int) (task Task, err error) {

	var id string
	if id, err = NewTaskID(); err != nil {
		return
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if pollIntervalMs <= 0 {
		pollIntervalMs = 1000
	}
	task = Task{
		TaskID:         id,
		Status:         TaskStatusWorking,
		CreatedAt:      now,
		LastUpdatedAt:  now,
		TTLMs:          ttlMs,
		PollIntervalMs: pollIntervalMs,
	}
	return
}
