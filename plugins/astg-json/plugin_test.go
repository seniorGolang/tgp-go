package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"tgp/core/data"
	"tgp/internal/model"
)

func TestExecuteWritesFile(t *testing.T) {

	t.Parallel()

	out := filepath.Join(t.TempDir(), "project.json")
	request := data.NewStorage()
	if err := request.Set("project", &model.Project{ModulePath: "example.com/app"}); err != nil {
		t.Fatalf("Set project: %v", err)
	}
	if err := request.Set(optionOut, out); err != nil {
		t.Fatalf("Set out: %v", err)
	}

	plugin := &AstgJSONPlugin{}
	if _, err := plugin.Execute(request); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var decoded model.Project
	if err = json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded.ModulePath != "example.com/app" {
		t.Fatalf("modulePath: got %q", decoded.ModulePath)
	}
}

func TestExecuteMissingProject(t *testing.T) {

	t.Parallel()

	plugin := &AstgJSONPlugin{}
	if _, err := plugin.Execute(data.NewStorage()); err == nil {
		t.Fatal("expected error when project is missing")
	}
}
