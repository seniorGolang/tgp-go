// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSkillBundle(t *testing.T) {

	root := t.TempDir()
	dir := filepath.Join(root, "code-review")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	skill := "---\nname: code-review\ndescription: Review diffs.\n---\n\n# Code review\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skill), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "references", "checklist.md"), []byte("# ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bundles, err := loadSkillBundles(root, []string{"code-review"})
	if err != nil {
		t.Fatal(err)
	}
	if len(bundles) != 1 {
		t.Fatalf("len=%d", len(bundles))
	}
	if bundles[0].URI != "skill://code-review/SKILL.md" {
		t.Fatalf("uri=%s", bundles[0].URI)
	}
	if _, ok := bundles[0].Files["skill://code-review/references/checklist.md"]; !ok {
		t.Fatalf("files=%v", bundles[0].Files)
	}
}

func TestLoadSkillBundleRejectsNameMismatch(t *testing.T) {

	root := t.TempDir()
	dir := filepath.Join(root, "ops")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	skill := "---\nname: other\ndescription: x\n---\n\n# x\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skill), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSkillBundles(root, []string{"ops"}); err == nil {
		t.Fatal("expected name mismatch error")
	}
}
