// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"encoding/json"
)

// DirectoryListFunc — динамический resources/directory/read.
type DirectoryListFunc func(ctx context.Context, uri string, cursor string, meta RequestMeta) (resources []Resource, nextCursor string, err error)

func (s *Engine) handleDirectoryRead(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		URI    string `json:"uri"`
		Cursor string `json:"cursor"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.URI == "" {
		return InvalidParams("resources/directory/read requires uri", nil)
	}
	var resources []Resource
	var next string
	switch {
	case s.ListDirectory != nil:
		if resources, next, err = s.ListDirectory(ctx, params.URI, params.Cursor, meta); err != nil {
			return err
		}
	case s.skills != nil:
		if resources, err = s.skills.Children(ctx, params.URI); err != nil {
			return err
		}
		var start, end int
		if start, end, next, err = PageBounds(len(resources), params.Cursor, s.listPageSize()); err != nil {
			return err
		}
		resources = resources[start:end]
	default:
		return MethodNotFound("resources/directory/read")
	}
	if resources == nil {
		resources = []Resource{}
	}
	return s.replyResult(emitter, msg.ID, ListResourcesResult{
		ResultType: ResultComplete,
		Resources:  resources,
		NextCursor: next,
		Meta:       s.withServerMeta(nil),
	})
}
