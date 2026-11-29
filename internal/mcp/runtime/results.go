// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

// EmptyResult — resultType complete без доменного payload.
type EmptyResult struct {
	ResultType string         `json:"resultType"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// ListToolsResult — tools/list.
type ListToolsResult struct {
	ResultType string         `json:"resultType"`
	Tools      []Tool         `json:"tools"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// ListResourcesResult — resources/list и resources/directory/read.
type ListResourcesResult struct {
	ResultType string         `json:"resultType"`
	Resources  []Resource     `json:"resources"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// ListTemplatesResult — resources/templates/list.
type ListTemplatesResult struct {
	ResultType        string             `json:"resultType"`
	ResourceTemplates []ResourceTemplate `json:"resourceTemplates"`
	NextCursor        string             `json:"nextCursor,omitempty"`
	TTLMs             int                `json:"ttlMs,omitempty"`
	CacheScope        string             `json:"cacheScope,omitempty"`
	Meta              map[string]any     `json:"_meta,omitempty"`
}

// ListPromptsResult — prompts/list.
type ListPromptsResult struct {
	ResultType string         `json:"resultType"`
	Prompts    []Prompt       `json:"prompts"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// ReadResourceResult — resources/read.
type ReadResourceResult struct {
	ResultType string             `json:"resultType"`
	Contents   []ResourceContents `json:"contents"`
	TTLMs      int                `json:"ttlMs,omitempty"`
	CacheScope string             `json:"cacheScope,omitempty"`
	Meta       map[string]any     `json:"_meta,omitempty"`
}

// GetPromptResult — prompts/get.
type GetPromptResult struct {
	ResultType  string          `json:"resultType"`
	Description string          `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
	Meta        map[string]any  `json:"_meta,omitempty"`
}

// CompleteResult — completion/complete.
type CompleteResult struct {
	ResultType string         `json:"resultType"`
	Completion Completion     `json:"completion"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// ListSkillsResult — skills/list.
type ListSkillsResult struct {
	ResultType string         `json:"resultType"`
	Skills     []Skill        `json:"skills"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// GetSkillResult — skills/get.
type GetSkillResult struct {
	ResultType string         `json:"resultType"`
	Skill      Skill          `json:"skill"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

// TaskResult — tasks/get и уведомления с полным task snapshot.
type TaskResult struct {
	ResultType string `json:"resultType"`
	Task
	Meta map[string]any `json:"_meta,omitempty"`
}
