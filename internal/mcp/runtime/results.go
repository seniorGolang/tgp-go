// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

type EmptyResult struct {
	ResultType string         `json:"resultType"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type ListToolsResult struct {
	ResultType string         `json:"resultType"`
	Tools      []Tool         `json:"tools"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type ListResourcesResult struct {
	ResultType string         `json:"resultType"`
	Resources  []Resource     `json:"resources"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type ListTemplatesResult struct {
	ResultType        string             `json:"resultType"`
	ResourceTemplates []ResourceTemplate `json:"resourceTemplates"`
	NextCursor        string             `json:"nextCursor,omitempty"`
	TTLMs             int                `json:"ttlMs,omitempty"`
	CacheScope        string             `json:"cacheScope,omitempty"`
	Meta              map[string]any     `json:"_meta,omitempty"`
}

type ListPromptsResult struct {
	ResultType string         `json:"resultType"`
	Prompts    []Prompt       `json:"prompts"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type ReadResourceResult struct {
	ResultType string             `json:"resultType"`
	Contents   []ResourceContents `json:"contents"`
	TTLMs      int                `json:"ttlMs,omitempty"`
	CacheScope string             `json:"cacheScope,omitempty"`
	Meta       map[string]any     `json:"_meta,omitempty"`
}

type GetPromptResult struct {
	ResultType  string          `json:"resultType"`
	Description string          `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
	Meta        map[string]any  `json:"_meta,omitempty"`
}

type CompleteResult struct {
	ResultType string         `json:"resultType"`
	Completion Completion     `json:"completion"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type ListSkillsResult struct {
	ResultType string         `json:"resultType"`
	Skills     []Skill        `json:"skills"`
	NextCursor string         `json:"nextCursor,omitempty"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type GetSkillResult struct {
	ResultType string         `json:"resultType"`
	Skill      Skill          `json:"skill"`
	TTLMs      int            `json:"ttlMs,omitempty"`
	CacheScope string         `json:"cacheScope,omitempty"`
	Meta       map[string]any `json:"_meta,omitempty"`
}

type TaskResult struct {
	ResultType string `json:"resultType"`
	Task
	Meta map[string]any `json:"_meta,omitempty"`
}
