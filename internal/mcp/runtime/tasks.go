// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
	"time"
)

const (
	TaskStatusWorking       = "working"
	TaskStatusInputRequired = "input_required"
	TaskStatusCompleted     = "completed"
	TaskStatusFailed        = "failed"
	TaskStatusCancelled     = "cancelled"
)

func (s *Engine) EnableTasks(store TaskStore) {

	if store == nil {
		store = NewMemoryTaskStore()
	}
	s.tasks = store
	s.setExtension(ExtTasks, map[string]any{})
	s.registerMethod("tasks/get", s.handleTasksGet)
	s.registerMethod("tasks/update", s.handleTasksUpdate)
	s.registerMethod("tasks/cancel", s.handleTasksCancel)
	s.taskSweepOnce.Do(func() {
		go s.sweepTasksLoop()
	})
}

func (s *Engine) sweepTasksLoop() {

	ticker := time.NewTicker(sessionSweepPeriod)
	defer ticker.Stop()
	for range ticker.C {
		s.tasks.SweepExpired(context.Background())
	}
}

func (s *Engine) StartTask(ctx context.Context, task Task) (result CallToolResult, err error) {

	if s.tasks == nil {
		err = NewProtocolError(ErrorInternal, "tasks extension is not enabled", nil)
		return
	}
	if task.TaskID == "" {
		if task, err = NewWorkingTask(task.TTLMs, task.PollIntervalMs); err != nil {
			return
		}
	}
	if task.Status == "" {
		task.Status = TaskStatusWorking
	}
	if task.CreatedAt == "" {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		task.CreatedAt = now
		task.LastUpdatedAt = now
	}
	if err = s.tasks.Put(ctx, task); err != nil {
		return
	}
	result = TaskResultFromTask(task)
	s.Hub.NotifyTask(task)
	return
}

func TaskResultFromTask(task Task) (result CallToolResult) {

	result.ResultType = ResultTask
	result.TaskID = task.TaskID
	result.Status = task.Status
	result.StatusMessage = task.StatusMessage
	result.CreatedAt = task.CreatedAt
	result.LastUpdatedAt = task.LastUpdatedAt
	result.TTLMs = task.TTLMs
	result.PollIntervalMs = task.PollIntervalMs
	return
}

func (s *Engine) handleTasksGet(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = meta
	if s.tasks == nil {
		return MethodNotFound("tasks/get")
	}
	var params struct {
		TaskID string `json:"taskId"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.TaskID == "" {
		return InvalidParams("tasks/get requires taskId", nil)
	}
	var task Task
	if task, err = s.tasks.Get(ctx, params.TaskID); err != nil {
		return err
	}
	return s.replyTask(emitter, msg.ID, task)
}

func (s *Engine) handleTasksUpdate(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = meta
	if s.tasks == nil {
		return MethodNotFound("tasks/update")
	}
	var params struct {
		TaskID         string         `json:"taskId"`
		InputResponses map[string]any `json:"inputResponses"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.TaskID == "" {
		return InvalidParams("tasks/update requires taskId", nil)
	}
	var task Task
	if task, err = s.tasks.Update(ctx, params.TaskID, func(item *Task) error {
		if item.Status != TaskStatusInputRequired && item.Status != TaskStatusWorking {
			return InvalidParams("task is not accepting input", nil)
		}
		if item.InputRequests == nil {
			item.InputRequests = map[string]any{}
		}
		for key := range params.InputResponses {
			delete(item.InputRequests, key)
		}
		if len(item.InputRequests) == 0 {
			item.InputRequests = nil
			item.Status = TaskStatusWorking
		}
		return nil
	}); err != nil {
		return err
	}
	s.Hub.NotifyTask(task)
	return s.replyResult(emitter, msg.ID, EmptyResult{
		ResultType: ResultComplete,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleTasksCancel(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	_ = meta
	if s.tasks == nil {
		return MethodNotFound("tasks/cancel")
	}
	var params struct {
		TaskID string `json:"taskId"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.TaskID == "" {
		return InvalidParams("tasks/cancel requires taskId", nil)
	}
	var task Task
	if task, err = s.tasks.Update(ctx, params.TaskID, func(item *Task) error {
		if item.Status == TaskStatusCompleted || item.Status == TaskStatusFailed || item.Status == TaskStatusCancelled {
			return nil
		}
		item.Status = TaskStatusCancelled
		item.InputRequests = nil
		return nil
	}); err != nil {
		return err
	}
	s.Hub.NotifyTask(task)
	return s.replyResult(emitter, msg.ID, EmptyResult{
		ResultType: ResultComplete,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) replyTask(emitter Emitter, id json.RawMessage, task Task) (err error) {

	return s.replyResult(emitter, id, TaskResult{
		ResultType: ResultComplete,
		Task:       task,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) requireTaskExtension(meta RequestMeta) (err error) {

	if ClientHasExtension(meta, ExtTasks) {
		return nil
	}
	return MissingExtension(ExtTasks)
}
