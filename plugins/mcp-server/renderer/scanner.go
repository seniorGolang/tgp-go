// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// skillBundle — один Agent Skill, прочитанный с диска для генерации.
type skillBundle struct {
	URI         string
	Frontmatter map[string]any
	Files       map[string][]byte
	Mimes       map[string]string
}

// loadSkillBundles читает skill-директории относительно baseDir.
func loadSkillBundles(baseDir string, paths []string) (bundles []skillBundle, err error) {

	for _, rel := range paths {
		rel = strings.TrimSpace(rel)
		if rel == "" {
			continue
		}
		dir := rel
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(baseDir, rel)
		}
		var bundle skillBundle
		if bundle, err = loadSkillBundle(dir); err != nil {
			return nil, fmt.Errorf("skill %q: %w", rel, err)
		}
		bundles = append(bundles, bundle)
	}
	return bundles, nil
}

func loadSkillBundle(dir string) (bundle skillBundle, err error) {

	info, statErr := os.Stat(dir)
	if statErr != nil {
		return bundle, statErr
	}
	if !info.IsDir() {
		return bundle, errors.New("not a directory")
	}
	name := filepath.Base(dir)
	baseURI := "skill://" + name
	skillMD := filepath.Join(dir, "SKILL.md")
	var raw []byte
	if raw, err = os.ReadFile(skillMD); err != nil {
		return bundle, fmt.Errorf("SKILL.md: %w", err)
	}
	var frontmatter map[string]any
	if frontmatter, err = parseFrontmatter(raw); err != nil {
		return bundle, err
	}
	fmName, _ := frontmatter["name"].(string)
	if strings.TrimSpace(fmName) == "" {
		return bundle, errors.New("SKILL.md frontmatter name is required")
	}
	if fmName != name {
		return bundle, fmt.Errorf("frontmatter name %q must match directory %q", fmName, name)
	}
	if _, ok := frontmatter["description"]; !ok {
		return bundle, errors.New("SKILL.md frontmatter description is required")
	}
	bundle = skillBundle{
		URI:         baseURI + "/SKILL.md",
		Frontmatter: frontmatter,
		Files:       map[string][]byte{},
		Mimes:       map[string]string{},
	}
	if err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error { //nolint:gocritic // sloppyReassign: named return; := даёт govet shadow
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(dir, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		uri := baseURI + "/" + rel
		var data []byte
		//nolint:gosec // G122 — skill dirs задаются в контракте на этапе генерации, не пользовательский HTTP-ввод
		if data, walkErr = os.ReadFile(path); walkErr != nil {
			return walkErr
		}
		bundle.Files[uri] = data
		bundle.Mimes[uri] = mimeForSkillFile(rel)
		return nil
	}); err != nil {
		return bundle, err
	}
	return bundle, nil
}

func parseFrontmatter(raw []byte) (frontmatter map[string]any, err error) {

	text := string(raw)
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		return nil, errors.New("SKILL.md must start with YAML frontmatter")
	}
	rest := text[3:]
	if strings.HasPrefix(rest, "\r\n") {
		rest = rest[2:]
	} else if strings.HasPrefix(rest, "\n") {
		rest = rest[1:]
	}
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, errors.New("SKILL.md frontmatter is not closed")
	}
	block := rest[:end]
	frontmatter = map[string]any{}
	if err = yaml.Unmarshal([]byte(block), &frontmatter); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}
	return frontmatter, nil
}

func mimeForSkillFile(rel string) (mime string) {

	switch strings.ToLower(filepath.Ext(rel)) {
	case ".md":
		return "text/markdown"
	case ".json":
		return "application/json"
	case ".html", ".htm":
		return "text/html"
	case ".txt":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}
