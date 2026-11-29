// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import "strings"

const (
	RefPrompt   = "ref/prompt"
	RefResource = "ref/resource"
)

type CompletionRef struct {
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
	URI  string `json:"uri,omitempty"`
}

type CompleteArgument struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type CompleteContext struct {
	Arguments map[string]string `json:"arguments,omitempty"`
}

type Completion struct {
	Values  []string `json:"values"`
	Total   int      `json:"total,omitempty"`
	HasMore bool     `json:"hasMore,omitempty"`
}

func ResolveCompletionRefKey(ref CompletionRef) (key string, err error) {

	switch strings.TrimSpace(ref.Type) {
	case RefPrompt:
		key = strings.TrimSpace(ref.Name)
		if key == "" {
			return "", InvalidParams("ref/prompt requires name", ref)
		}
		return key, nil
	case RefResource:
		key = strings.TrimSpace(ref.URI)
		if key == "" {
			return "", InvalidParams("ref/resource requires uri", ref)
		}
		return key, nil
	case "":
		return "", InvalidParams("completion ref.type is required", ref)
	default:
		return "", InvalidParams("unsupported completion ref.type", ref)
	}
}
