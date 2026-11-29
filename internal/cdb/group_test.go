// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package cdb

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeGroupName(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		group string
		want  string
	}{
		{name: "empty", group: "", want: "default"},
		{name: "spaces", group: "   ", want: "default"},
		{name: "root dir", group: "contracts", want: "contracts"},
		{name: "dot prefix", group: "./contracts", want: "contracts"},
		{name: "nested dir", group: "contracts/external", want: "contracts.external"},
		{name: "trailing slash", group: "contracts/external/", want: "contracts.external"},
		{name: "deep path", group: "internal/clients/interfaces", want: "internal.clients.interfaces"},
		{name: "invalid chars", group: "contracts ext:v1", want: "contracts-ext-v1"},
		{name: "dots only", group: "...", want: "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := NormalizeGroupName(tt.group); got != tt.want {
				t.Fatalf("NormalizeGroupName(%q) = %q, want %q", tt.group, got, tt.want)
			}
		})
	}
}

func TestUpsertProjectGroups(t *testing.T) {

	t.Parallel()

	root := t.TempDir()
	idx := &Index{
		Version:  indexVersion,
		Aliases:  map[string]string{},
		Projects: map[string]ProjectMeta{},
	}

	var rootFile string
	var err error
	if rootFile, err = UpsertProject(root, idx, "proj", "origin", "example.com/app", "main", VersionKindBranch, "contracts"); err != nil {
		t.Fatalf("UpsertProject root group: %v", err)
	}
	if rootFile != "proj/branch/main/contracts.astg" {
		t.Fatalf("root group file = %q", rootFile)
	}

	var extFile string
	if extFile, err = UpsertProject(root, idx, "proj", "origin", "example.com/app", "main", VersionKindBranch, "contracts/external"); err != nil {
		t.Fatalf("UpsertProject external group: %v", err)
	}
	if extFile != "proj/branch/main/contracts.external.astg" {
		t.Fatalf("external group file = %q", extFile)
	}

	meta := idx.Projects["proj"].Versions["main"]
	if len(meta.Groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(meta.Groups))
	}
	if meta.Groups["contracts"].ProjectFile != rootFile {
		t.Fatalf("first group file = %q, want %q", meta.Groups["contracts"].ProjectFile, rootFile)
	}
	if meta.Groups["contracts.external"].ProjectFile != extFile {
		t.Fatalf("second group file = %q, want %q", meta.Groups["contracts.external"].ProjectFile, extFile)
	}

	// Повторное сохранение группы перезаписывает только её запись.
	normalized := NormalizeGroupName("./contracts")
	if normalized != "contracts" {
		t.Fatalf("normalized group = %q, want contracts", normalized)
	}
	var again string
	if again, err = UpsertProject(root, idx, "proj", "origin", "example.com/app", "main", VersionKindBranch, "./contracts"); err != nil {
		t.Fatalf("UpsertProject again: %v", err)
	}
	if again != rootFile {
		t.Fatalf("re-saved file = %q, want %q", again, rootFile)
	}
	if len(idx.Projects["proj"].Versions["main"].Groups) != 2 {
		t.Fatalf("groups after re-save = %d, want 2", len(idx.Projects["proj"].Versions["main"].Groups))
	}

	// Другая версия не затирает существующую.
	if _, err = UpsertProject(root, idx, "proj", "origin", "example.com/app", "v1", VersionKindTag, "contracts"); err != nil {
		t.Fatalf("UpsertProject other version: %v", err)
	}
	if len(idx.Projects["proj"].Versions) != 2 {
		t.Fatalf("versions = %d, want 2", len(idx.Projects["proj"].Versions))
	}
}

func TestResolveRefGroups(t *testing.T) {

	t.Parallel()

	now := time.Now().UTC().Format(time.RFC3339)
	idx := &Index{
		Version:  indexVersion,
		Aliases:  map[string]string{},
		Projects: map[string]ProjectMeta{},
	}
	idx.Projects["proj"] = ProjectMeta{
		Origin:     "origin",
		ModulePath: "example.com/app",
		Versions: map[string]VersionMeta{
			"main": {
				Kind:    VersionKindBranch,
				Updated: now,
				Groups: map[string]GroupMeta{
					"contracts":          {ProjectFile: "proj/branch/main/contracts.astg"},
					"contracts.external": {ProjectFile: "proj/branch/main/contracts.external.astg"},
				},
			},
			"v1": {
				Kind:    VersionKindTag,
				Updated: "2026-01-01T00:00:00Z",
				Groups: map[string]GroupMeta{
					"contracts": {ProjectFile: "proj/tag/v1/contracts.astg"},
				},
			},
		},
	}

	t.Run("bare ref resolves latest version", func(t *testing.T) {
		t.Parallel()

		key, version, meta, err := ResolveRef(idx, Ref{ProjectKey: "proj"})
		if err != nil {
			t.Fatalf("ResolveRef: %v", err)
		}
		if key != "proj" || version != "main" {
			t.Fatalf("resolved = %s@%s, want proj@main", key, version)
		}
		if len(meta.Groups) != 2 {
			t.Fatalf("groups = %d, want 2", len(meta.Groups))
		}
	})

	t.Run("pinned version resolves its groups", func(t *testing.T) {
		t.Parallel()

		_, version, meta, err := ResolveRef(idx, Ref{ProjectKey: "proj", Version: "v1"})
		if err != nil {
			t.Fatalf("ResolveRef: %v", err)
		}
		if version != "v1" {
			t.Fatalf("version = %q, want v1", version)
		}
		if len(meta.Groups) != 1 {
			t.Fatalf("groups = %d, want 1", len(meta.Groups))
		}
	})

	t.Run("unknown project", func(t *testing.T) {
		t.Parallel()

		if _, _, _, err := ResolveRef(idx, Ref{ProjectKey: "missing"}); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("unknown version", func(t *testing.T) {
		t.Parallel()

		if _, _, _, err := ResolveRef(idx, Ref{ProjectKey: "proj", Version: "nope"}); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestListGroupsSorted(t *testing.T) {

	t.Parallel()

	meta := VersionMeta{Groups: map[string]GroupMeta{
		"contracts.external": {ProjectFile: "b.astg"},
		"contracts":          {ProjectFile: "a.astg"},
	}}

	groups := ListGroups(meta)
	if strings.Join(groups, ",") != "contracts,contracts.external" {
		t.Fatalf("groups = %v", groups)
	}
}

func TestResolveGroup(t *testing.T) {

	t.Parallel()

	meta := VersionMeta{Groups: map[string]GroupMeta{
		"contracts":          {ProjectFile: "proj/branch/main/contracts.astg"},
		"contracts.external": {ProjectFile: "proj/branch/main/contracts.external.astg"},
	}}

	t.Run("exact name", func(t *testing.T) {
		t.Parallel()

		file, err := ResolveGroup(meta, "contracts.external")
		if err != nil {
			t.Fatalf("ResolveGroup: %v", err)
		}
		if file != "proj/branch/main/contracts.external.astg" {
			t.Fatalf("file = %q", file)
		}
	})

	t.Run("raw dir path normalizes", func(t *testing.T) {
		t.Parallel()

		file, err := ResolveGroup(meta, "contracts/external")
		if err != nil {
			t.Fatalf("ResolveGroup: %v", err)
		}
		if file != "proj/branch/main/contracts.external.astg" {
			t.Fatalf("file = %q", file)
		}
	})

	t.Run("unknown group lists available", func(t *testing.T) {
		t.Parallel()

		_, err := ResolveGroup(meta, "missing")
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "contracts, contracts.external") {
			t.Fatalf("error must list available groups, got: %v", err)
		}
	})
}

func TestResolveGroupEmptyVersion(t *testing.T) {

	t.Parallel()

	if _, err := ResolveGroup(VersionMeta{}, "contracts"); err == nil {
		t.Fatal("expected error for version without groups")
	}
}
