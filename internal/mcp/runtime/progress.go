// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import "context"

type progressKey struct{}

type ProgressSink interface {
	Progress(progress float64, total *float64, message string) (err error)
}

func WithProgressSink(ctx context.Context, sink ProgressSink) (out context.Context) {

	return context.WithValue(ctx, progressKey{}, sink)
}

func Progress(ctx context.Context, progress float64, total *float64, message string) (err error) {

	sink, _ := ctx.Value(progressKey{}).(ProgressSink)
	if sink == nil {
		return nil
	}
	return sink.Progress(progress, total, message)
}
