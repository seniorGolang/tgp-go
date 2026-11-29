// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/base64"
	"encoding/json"
)

// TextContent создаёт text content block.
func TextContent(text string) (content Content) {

	return Content{Type: ContentTypeText, Text: text}
}

// ImageContent создаёт image content block (base64 data).
func ImageContent(data []byte, mimeType string) (content Content) {

	return Content{Type: ContentTypeImage, MimeType: mimeType, Data: base64.StdEncoding.EncodeToString(data)}
}

// AudioContent создаёт audio content block (base64 data).
func AudioContent(data []byte, mimeType string) (content Content) {

	return Content{Type: ContentTypeAudio, MimeType: mimeType, Data: base64.StdEncoding.EncodeToString(data)}
}

// ResourceLinkContent создаёт resource_link content block.
func ResourceLinkContent(uri string, name string) (content Content) {

	return Content{Type: ContentTypeResourceLink, URI: uri, Name: name}
}

// ResourceContentsText — text resource contents.
func ResourceContentsText(uri string, mimeType string, text string) (contents ResourceContents) {

	return ResourceContents{URI: uri, MimeType: mimeType, Text: text}
}

// ResourceContentsBlob — binary resource contents (base64 blob).
func ResourceContentsBlob(uri string, mimeType string, data []byte) (contents ResourceContents) {

	return ResourceContents{URI: uri, MimeType: mimeType, Blob: base64.StdEncoding.EncodeToString(data)}
}

// ToolResultFromContents упаковывает content blocks.
func ToolResultFromContents(contents []Content, isError bool) (result CallToolResult) {

	result.ResultType = ResultComplete
	result.IsError = isError
	result.Content = contents
	return
}

// ToolResultFromValue упаковывает значение в CallToolResult.
func ToolResultFromValue(value any, mode string, isError bool) (result CallToolResult, err error) {

	result.ResultType = ResultComplete
	result.IsError = isError
	switch mode {
	case "text":
		var raw []byte
		if raw, err = json.Marshal(value); err != nil {
			return
		}
		result.Content = []Content{TextContent(string(raw))}
	case "structured":
		result.StructuredContent = value
	default:
		var raw []byte
		if raw, err = json.Marshal(value); err != nil {
			return
		}
		result.StructuredContent = value
		result.Content = []Content{TextContent(string(raw))}
	}
	return
}

// ToolResultFromAny выбирает content-blocks / CallToolResult / schema value.
func ToolResultFromAny(value any, mode string, isError bool) (result CallToolResult, err error) {

	switch typed := value.(type) {
	case CallToolResult:
		result = typed
		if result.ResultType == "" {
			result.ResultType = ResultComplete
		}
		return
	case []Content:
		return ToolResultFromContents(typed, isError), nil
	case Content:
		return ToolResultFromContents([]Content{typed}, isError), nil
	case nil:
		return ToolResultFromValue(map[string]any{}, mode, isError)
	case string, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return ToolResultFromValue(value, mode, isError)
	}
	var raw []byte
	if raw, err = json.Marshal(value); err != nil {
		return
	}
	if blocks, ok := asContentBlocks(raw); ok {
		return ToolResultFromContents(blocks, isError), nil
	}
	return ToolResultFromValue(value, mode, isError)
}

// isContentBlockType — type из закрытого union MCP content blocks.
func isContentBlockType(typeName string) (ok bool) {

	switch typeName {
	case ContentTypeText, ContentTypeImage, ContentTypeAudio, ContentTypeResourceLink, ContentTypeResource:
		return true
	default:
		return false
	}
}

// asContentBlocks распознаёт JSON как []Content только при валидных дискриминаторах всех элементов.
func asContentBlocks(raw []byte) (blocks []Content, ok bool) {

	if err := json.Unmarshal(raw, &blocks); err != nil || len(blocks) == 0 {
		return nil, false
	}
	for _, block := range blocks {
		if !isContentBlockType(block.Type) {
			return nil, false
		}
	}
	return blocks, true
}

// PromptMessagesFromValue нормализует результат prompt в []PromptMessage.
func PromptMessagesFromValue(value any) (messages []PromptMessage, err error) {

	switch typed := value.(type) {
	case []PromptMessage:
		return typed, nil
	case PromptMessage:
		return []PromptMessage{typed}, nil
	case []string:
		messages = make([]PromptMessage, 0, len(typed))
		for _, text := range typed {
			messages = append(messages, PromptMessage{Role: "user", Content: TextContent(text)})
		}
		return
	case string:
		return []PromptMessage{{Role: "user", Content: TextContent(typed)}}, nil
	}
	var raw []byte
	if raw, err = json.Marshal(value); err != nil {
		return
	}
	if err = json.Unmarshal(raw, &messages); err == nil && len(messages) > 0 && messages[0].Role != "" {
		for index := range messages {
			if messages[index].Content.Type == "" && messages[index].Content.Text != "" {
				messages[index].Content.Type = ContentTypeText
			}
		}
		return messages, nil
	}
	err = nil
	messages = []PromptMessage{{Role: "user", Content: TextContent(string(raw))}}
	return
}

// ToolResultFromError упаковывает ошибку исполнения tool как isError result.
func ToolResultFromError(message string) (result CallToolResult) {

	result.ResultType = ResultComplete
	result.IsError = true
	result.Content = []Content{TextContent(message)}
	return
}
