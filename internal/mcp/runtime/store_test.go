// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"testing"
	"time"
)

// TestMemoryTaskStorePutNormalizesCreatedAt — Put нормализует пустой или
// непарсящийся CreatedAt в now: иначе задача никогда не считается просроченной.
func TestMemoryTaskStorePutNormalizesCreatedAt(t *testing.T) {

	store := NewMemoryTaskStore()
	ttl := int64(10)
	task := Task{TaskID: "t1", Status: TaskStatusWorking, TTLMs: &ttl, CreatedAt: "not-a-time"}
	if err := store.Put(context.Background(), task); err != nil {
		t.Fatalf("put: %v", err)
	}
	time.Sleep(15 * time.Millisecond)
	if _, err := store.Get(context.Background(), "t1"); err == nil {
		t.Fatal("задача с нормализованным CreatedAt должна выселяться по TTL")
	}

	broken := Task{TaskID: "t2", Status: TaskStatusWorking, TTLMs: &ttl}
	if err := store.Put(context.Background(), broken); err != nil {
		t.Fatalf("put: %v", err)
	}
	time.Sleep(15 * time.Millisecond)
	if _, err := store.Get(context.Background(), "t2"); err == nil {
		t.Fatal("задача без CreatedAt должна выселяться по TTL после нормализации")
	}
}

// TestMemoryTaskStoreSweepExpired — SweepExpired выселяет просроченные задачи,
// к которым после создания никто не обращался.
func TestMemoryTaskStoreSweepExpired(t *testing.T) {

	store := NewMemoryTaskStore()
	ttl := int64(10)
	task, err := NewWorkingTask(&ttl, 0)
	if err != nil {
		t.Fatalf("new task: %v", err)
	}
	if err = store.Put(context.Background(), task); err != nil {
		t.Fatalf("put: %v", err)
	}
	time.Sleep(15 * time.Millisecond)
	store.SweepExpired(context.Background())
	store.mu.RLock()
	_, ok := store.items[task.TaskID]
	store.mu.RUnlock()
	if ok {
		t.Fatal("просроченная задача должна быть выселена SweepExpired")
	}
}

// TestTaskExpiredNilTTLDeclaration — TTLMs == nil: декларация «без TTL»,
// такая задача выселению не подлежит.
func TestTaskExpiredNilTTLDeclaration(t *testing.T) {

	task := Task{TaskID: "t3", CreatedAt: time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)}
	if taskExpired(task, time.Now()) {
		t.Fatal("nil TTLMs — по декларации разработчика задача бессрочна")
	}
	zero := int64(0)
	task.TTLMs = &zero
	if taskExpired(task, time.Now()) {
		t.Fatal("нулевой TTLMs не должен трактоваться как истёкший")
	}
}
