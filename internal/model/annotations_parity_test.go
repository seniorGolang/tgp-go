package model_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Тест паритета документации: каждый ключ @tg-аннотации, объявленный константой
// в коде, обязан присутствовать в каноническом каталоге агентского скила
// (plugins/astg/skills/tgp/references/contracts.md) и в справочнике плагина
// своего домена. Дрейф документации от кода начинает падать здесь, а не в
// работе агентов.

const (
	skillRoot    = "../../plugins/astg/skills/tgp"
	skillCatalog = skillRoot + "/references/contracts.md"
	pluginDocMCP = "../../plugins/mcp-server/plugin.md"
	pluginDocAst = "../../plugins/astg/plugin.md"

	// Не @tg-ключи, а внутренние значения, живущие рядом с Tag-константами.
	excluded = ",inline\ndumper\npath\n"
)

// tagSources — файлы, из которых собираются константы @tg-ключей, и предикат
// отбора const-имён. Относительные пути — от каталога пакета internal/model.
var tagSources = map[string]func(name string) bool{
	"annotations.go": func(name string) bool { return strings.HasPrefix(name, "Tag") },
	"handler.go":     func(name string) bool { return strings.HasPrefix(name, "Tag") },
	"logskip.go":     func(name string) bool { return strings.HasPrefix(name, "Tag") },
	"../../plugins/swagger/generator/constants.go":  func(name string) bool { return strings.HasPrefix(name, "tag") },
	"../../plugins/client-ts/renderer/constants.go": func(name string) bool { return strings.HasPrefix(name, "tag") },
}

func collectTagKeys(t *testing.T) (keys []string) {
	t.Helper()

	for rel, keep := range tagSources {
		path := rel
		if _, err := os.Stat(path); err != nil {
			path = filepath.Join(".", rel)
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		ast.Inspect(file, func(n ast.Node) bool {
			gen, ok := n.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				return true
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, id := range vs.Names {
					if !keep(id.Name) || i >= len(vs.Values) {
						continue
					}
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					value := strings.Trim(lit.Value, "`\"")
					if strings.Contains(excluded, value+"\n") || strings.ContainsRune(value, ',') {
						continue
					}
					keys = append(keys, value)
				}
			}
			return true
		})
	}
	return keys
}

func read(t *testing.T, path string) (content string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestAnnotationsParity(t *testing.T) {
	catalog := read(t, skillCatalog)
	docAst := read(t, pluginDocAst)
	docMCP := read(t, pluginDocMCP)

	for _, key := range collectTagKeys(t) {
		if !strings.Contains(catalog, key) {
			t.Errorf("ключ @tg %q отсутствует в %s — дополните каталог аннотаций", key, skillCatalog)
		}
		if strings.HasPrefix(key, "mcp") {
			if !strings.Contains(docMCP, key) {
				t.Errorf("ключ @tg %q отсутствует в %s — дополните справочник плагина mcp-server", key, pluginDocMCP)
			}
			continue
		}
		if !strings.Contains(docAst, key) {
			t.Errorf("ключ @tg %q отсутствует в %s — дополните справочник плагина astg", key, pluginDocAst)
		}
	}
}
