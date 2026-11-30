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

type TaskStore interface {
	Put(ctx context.Context, task Task) (err error)
	Get(ctx context.Context, taskID string) (task Task, err error)
	Update(ctx context.Context, taskID string, apply func(task *Task) error) (task Task, err error)
	SweepExpired(ctx context.Context)
}

type MemoryTaskStore struct {
	mu    sync.RWMutex
	items map[string]Task
}

func NewMemoryTaskStore() (store *MemoryTaskStore) {

	return &MemoryTaskStore{items: map[string]Task{}}
}

func taskExpired(task Task, now time.Time) (expired bool) {

	ttl := defaultTaskTTL
	if task.TTLMs != nil && *task.TTLMs > 0 {
		ttl = time.Duration(*task.TTLMs) * time.Millisecond
	}
	createdAt, parseErr := time.Parse(time.RFC3339Nano, task.CreatedAt)
	if parseErr != nil {
		return true
	}
	return now.After(createdAt.Add(ttl))
}

func (s *MemoryTaskStore) Put(ctx context.Context, task Task) (err error) {

	_ = ctx
	if task.TaskID == "" {
		return InvalidParams("taskId is required", nil)
	}
	if _, parseErr := time.Parse(time.RFC3339Nano, task.CreatedAt); parseErr != nil || task.CreatedAt == "" {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		task.CreatedAt = now
		task.LastUpdatedAt = now
	}
	now := time.Now()
	s.mu.Lock()
	s.sweepExpiredLocked(now)
	s.items[task.TaskID] = task
	s.mu.Unlock()
	return nil
}

func (s *MemoryTaskStore) SweepExpired(ctx context.Context) {

	_ = ctx
	now := time.Now()
	s.mu.Lock()
	s.sweepExpiredLocked(now)
	s.mu.Unlock()
}

func (s *MemoryTaskStore) sweepExpiredLocked(now time.Time) {

	for id, item := range s.items {
		if taskExpired(item, now) {
			delete(s.items, id)
		}
	}
}

func (s *MemoryTaskStore) Get(ctx context.Context, taskID string) (task Task, err error) {

	_ = ctx
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[taskID]
	if !ok {
		err = InvalidParams("unknown taskId", nil)
		return
	}
	if taskExpired(item, now) {
		delete(s.items, taskID)
		err = InvalidParams("unknown taskId", nil)
		return
	}
	task = item
	return
}

func (s *MemoryTaskStore) Update(ctx context.Context, taskID string, apply func(task *Task) error) (task Task, err error) {

	_ = ctx
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[taskID]
	if !ok {
		err = InvalidParams("unknown taskId", nil)
		return
	}
	if taskExpired(item, now) {
		delete(s.items, taskID)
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

func NewTaskID() (taskID string, err error) {

	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return
	}
	taskID = hex.EncodeToString(raw)
	return
}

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
