// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package parser

import (
	"fmt"
	"go/types"
	"runtime"
	"testing"
)

// brokenExportImporter имитирует ридер, собранный более старым тулчейном:
// export data хоста новее, pkgbits паникует при чтении версии формата.
type brokenExportImporter struct{}

func (brokenExportImporter) Import(pkgPath string) (pkg *types.Package, err error) {

	panic(fmt.Errorf("cannot decode %q, export data version 5 is greater than maximum supported version 4", pkgPath))
}

// Проверка системного фикса: после обновления go на хосте export data
// несовместима с ридером плагина, типы системных пакетов должны браться из исходников.
func TestFileSystemImporter_brokenExportDataFallsBackToSource(t *testing.T) {

	t.Setenv("GOROOT", runtime.GOROOT())

	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}
	loader.gcImporter = brokenExportImporter{}

	importer := &FileSystemImporter{
		loader:          loader,
		cache:           make(map[string]*types.Package),
		lazyMode:        true,
		requiredImports: map[string]bool{"context": true},
	}

	pkg, err := importer.Import("context")
	if err != nil {
		t.Fatalf("source fallback: %v", err)
	}

	if pkg.Name() != "context" {
		t.Fatalf("package name: %q", pkg.Name())
	}
	if pkg.Scope().Lookup("Context") == nil {
		t.Fatal("context.Context missing after source fallback — types were silently dropped")
	}
}
