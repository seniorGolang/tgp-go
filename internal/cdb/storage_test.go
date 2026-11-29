package cdb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tgp/internal/model"
)

func TestWriteProjectRoundTrip(t *testing.T) {

	t.Parallel()

	root := t.TempDir()
	project := &model.Project{ModulePath: "example.com/app"}
	if err := WriteProject(root, "proj/branch/main.astg", project); err != nil {
		t.Fatalf("WriteProject: %v", err)
	}

	got, err := ReadProject(root, "proj/branch/main.astg")
	if err != nil {
		t.Fatalf("ReadProject: %v", err)
	}
	if got.ModulePath != project.ModulePath {
		t.Fatalf("ModulePath = %q, want %q", got.ModulePath, project.ModulePath)
	}
	assertNoTempFiles(t, root)
}

func TestSaveIndexRoundTrip(t *testing.T) {

	t.Parallel()

	root := t.TempDir()
	idx := &Index{
		Version:  indexVersion,
		Aliases:  map[string]string{},
		Projects: map[string]ProjectMeta{},
	}
	var err error
	if _, err = UpsertProject(root, idx, "proj", "origin", "example.com/app", "main", VersionKindBranch, "contracts"); err != nil {
		t.Fatalf("UpsertProject: %v", err)
	}
	if err = SaveIndex(root, idx); err != nil {
		t.Fatalf("SaveIndex: %v", err)
	}

	var loaded *Index
	if loaded, err = LoadIndex(root); err != nil {
		t.Fatalf("LoadIndex: %v", err)
	}
	if _, ok := loaded.Projects["proj"]; !ok {
		t.Fatal("expected proj in index")
	}

	if _, err = UpsertProject(root, loaded, "proj", "origin", "example.com/app", "feature", VersionKindBranch, "contracts"); err != nil {
		t.Fatalf("UpsertProject second: %v", err)
	}
	if err = SaveIndex(root, loaded); err != nil {
		t.Fatalf("SaveIndex second: %v", err)
	}

	var again *Index
	if again, err = LoadIndex(root); err != nil {
		t.Fatalf("LoadIndex second: %v", err)
	}
	if len(again.Projects["proj"].Versions) != 2 {
		t.Fatalf("versions = %d, want 2", len(again.Projects["proj"].Versions))
	}
	assertNoTempFiles(t, root)
}

func assertNoTempFiles(t *testing.T, root string) {

	t.Helper()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && strings.Contains(d.Name(), ".tmp.") {
			t.Fatalf("temp file left behind: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}
