// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.

package gantt

import (
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewChart(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name string
		opts []Option
		want string
	}{
		{
			name: "simple chart without options",
			opts: nil,
			want: "gantt",
		},
		{
			name: "chart with title",
			opts: []Option{WithTitle("Project Schedule")},
			want: `gantt
    title Project Schedule`,
		},
		{
			name: "chart with all options",
			opts: []Option{
				WithTitle("Project Schedule"),
				WithDateFormat("YYYY-MM-DD"),
				WithAxisFormat("%Y-%m-%d"),
				WithTickInterval("1week"),
				WithTodayMarker("off"),
				WithExcludes("weekends", "2024-01-01"),
			},
			want: `gantt
    title Project Schedule
    dateFormat YYYY-MM-DD
    axisFormat %Y-%m-%d
    tickInterval 1week
    todayMarker off
    excludes weekends
    excludes 2024-01-01`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := NewChart(io.Discard, tt.opts...)
			got := strings.ReplaceAll(c.String(), "\r\n", "\n")

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("value is mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestChart_ComplexExample(t *testing.T) {

	t.Parallel()

	c := NewChart(io.Discard,
		WithTitle("Project Plan"),
		WithDateFormat("YYYY-MM-DD"),
	).
		Section("Planning").
		DoneTaskWithID("Requirements", "req", "2024-01-01", "7d").
		DoneTaskWithID("Design", "design", "2024-01-08", "5d").
		LF().
		Section("Development").
		CriticalActiveTaskWithID("Implementation", "impl", "2024-01-15", "14d").
		TaskAfterWithID("Testing", "test", "impl", "7d").
		LF().
		Section("Deployment").
		TaskAfter("Deploy", "test", "2d").
		CriticalMilestone("Go Live", "2024-02-10")

	want := `gantt
    title Project Plan
    dateFormat YYYY-MM-DD
    section Planning
    Requirements :done, req, 2024-01-01, 7d
    Design :done, design, 2024-01-08, 5d

    section Development
    Implementation :crit, active, impl, 2024-01-15, 14d
    Testing :test, after impl, 7d

    section Deployment
    Deploy :after test, 2d
    Go Live :crit, milestone, 2024-02-10, 0d`

	got := strings.ReplaceAll(c.String(), "\r\n", "\n")

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("value is mismatch (-want +got):\n%s", diff)
	}
}
