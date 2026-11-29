// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"maps"
	"slices"
	"sync"
)

// SubscriptionFilter — filter из subscriptions/listen.
type SubscriptionFilter struct {
	ToolsListChanged      bool     `json:"toolsListChanged,omitempty"`
	PromptsListChanged    bool     `json:"promptsListChanged,omitempty"`
	ResourcesListChanged  bool     `json:"resourcesListChanged,omitempty"`
	ResourceSubscriptions []string `json:"resourceSubscriptions,omitempty"`
	TaskSubscriptions     []string `json:"taskSubscriptions,omitempty"`
}

// Subscription — активная подписка.
type Subscription struct {
	ID     json.RawMessage
	Filter SubscriptionFilter
	Send   func(msg Message) error
}

// Hub хранит активные subscriptions.
type Hub struct {
	mu   sync.RWMutex
	subs map[string]*Subscription
}

// NewHub создаёт Hub.
func NewHub() (hub *Hub) {

	return &Hub{subs: map[string]*Subscription{}}
}

// Add регистрирует подписку.
func (h *Hub) Add(sub *Subscription) {

	if h == nil || sub == nil {
		return
	}
	h.mu.Lock()
	h.subs[string(sub.ID)] = sub
	h.mu.Unlock()
}

// Remove удаляет подписку.
func (h *Hub) Remove(id json.RawMessage) {

	if h == nil {
		return
	}
	h.mu.Lock()
	delete(h.subs, string(id))
	h.mu.Unlock()
}

// NotifyToolsListChanged рассылает notifications/tools/list_changed.
func (h *Hub) NotifyToolsListChanged() {

	h.broadcast(func(sub *Subscription) bool {
		return sub.Filter.ToolsListChanged
	}, "notifications/tools/list_changed", map[string]any{})
}

// NotifyPromptsListChanged рассылает notifications/prompts/list_changed.
func (h *Hub) NotifyPromptsListChanged() {

	h.broadcast(func(sub *Subscription) bool {
		return sub.Filter.PromptsListChanged
	}, "notifications/prompts/list_changed", map[string]any{})
}

// NotifyResourcesListChanged рассылает notifications/resources/list_changed.
func (h *Hub) NotifyResourcesListChanged() {

	h.broadcast(func(sub *Subscription) bool {
		return sub.Filter.ResourcesListChanged
	}, "notifications/resources/list_changed", map[string]any{})
}

// NotifyResourceUpdated рассылает notifications/resources/updated.
func (h *Hub) NotifyResourceUpdated(uri string) {

	h.broadcast(func(sub *Subscription) bool {
		return slices.Contains(sub.Filter.ResourceSubscriptions, uri)
	}, "notifications/resources/updated", map[string]any{"uri": uri})
}

// NotifyTask рассылает notifications/tasks подписчикам taskId.
func (h *Hub) NotifyTask(task Task) {

	payload := map[string]any{
		"taskId":         task.TaskID,
		"status":         task.Status,
		"createdAt":      task.CreatedAt,
		"lastUpdatedAt":  task.LastUpdatedAt,
		"ttlMs":          task.TTLMs,
		"pollIntervalMs": task.PollIntervalMs,
	}
	if task.StatusMessage != "" {
		payload["statusMessage"] = task.StatusMessage
	}
	if len(task.InputRequests) > 0 {
		payload["inputRequests"] = task.InputRequests
	}
	if task.Result != nil {
		payload["result"] = task.Result
	}
	if task.Error != nil {
		payload["error"] = task.Error
	}
	h.broadcast(func(sub *Subscription) bool {
		return slices.Contains(sub.Filter.TaskSubscriptions, task.TaskID)
	}, "notifications/tasks", payload)
}

func (h *Hub) broadcast(match func(*Subscription) bool, method string, params map[string]any) {

	if h == nil {
		return
	}
	h.mu.RLock()
	subs := make([]*Subscription, 0, len(h.subs))
	for _, sub := range h.subs {
		if match(sub) {
			subs = append(subs, sub)
		}
	}
	h.mu.RUnlock()
	for _, sub := range subs {
		payload := map[string]any{}
		maps.Copy(payload, params)
		payload["_meta"] = map[string]any{MetaSubscriptionID: jsonRawAsAny(sub.ID)}
		msg, err := NewNotification(method, payload)
		if err != nil || sub.Send == nil {
			continue
		}
		_ = sub.Send(msg)
	}
}

func jsonRawAsAny(raw json.RawMessage) (value any) {

	_ = json.Unmarshal(raw, &value)
	return value
}
