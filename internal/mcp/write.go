// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package mcp

import (
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"tgp/internal/generated"
)

//go:embed runtime/*.go
var runtimeFS embed.FS

// WriteRuntime копирует MCP runtime в outDir с нужным package name.
func WriteRuntime(outDir string, pkgName string) (err error) {

	if pkgName == "" {
		return errors.New("mcp runtime package name is required")
	}
	if err = os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create mcp runtime directory: %w", err)
	}
	var entries []fs.DirEntry
	if entries, err = fs.ReadDir(runtimeFS, "runtime"); err != nil {
		return fmt.Errorf("read mcp runtime embed: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		var source []byte
		if source, err = runtimeFS.ReadFile("runtime/" + name); err != nil {
			return fmt.Errorf("read mcp runtime %q: %w", name, err)
		}
		body := string(source)
		if idx := strings.Index(body, "\npackage "); idx >= 0 {
			body = body[idx+1:]
		}
		content := strings.Replace(body, "package runtime", "package "+pkgName, 1)
		content = generated.ByToolGatewayComment + "\n\n" + content
		var formatted []byte
		if formatted, err = format.Source([]byte(content)); err != nil {
			return fmt.Errorf("format mcp runtime %q: %w", name, err)
		}
		if err = os.WriteFile(filepath.Join(outDir, name), formatted, 0o600); err != nil {
			return fmt.Errorf("write mcp runtime %q: %w", name, err)
		}
	}
	return nil
}
