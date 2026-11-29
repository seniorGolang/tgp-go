// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package parser

import (
	"sync"
	"testing"
)

func TestLoadPackageLazy_clearsNilPlaceholderOnTypecheckFailure(t *testing.T) {

	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}

	loader.resolver.resolveCacheMu.Lock()
	loader.resolver.resolveCache["example/broken"] = t.TempDir()
	loader.resolver.resolveCacheMu.Unlock()

	_, err = loader.LoadPackageLazy("example/broken")
	if err == nil {
		t.Fatal("expected typecheck/parse failure for empty package")
	}

	if info, ok := loader.GetPackage("example/broken"); ok || info != nil {
		t.Fatalf("failed load must not leave cache entry, ok=%v info=%v", ok, info)
	}

	loader.mu.RLock()
	_, exists := loader.cache["example/broken"]
	loader.mu.RUnlock()
	if exists {
		t.Fatal("nil placeholder must be deleted after failed Check")
	}
}

func TestGetPackage_treatsNilPlaceholderAsMiss(t *testing.T) {

	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}

	loader.mu.Lock()
	loader.cache["example/ghost"] = nil
	loader.mu.Unlock()

	info, ok := loader.GetPackage("example/ghost")
	if ok || info != nil {
		t.Fatalf("nil placeholder must be a miss, ok=%v info=%v", ok, info)
	}
}

func TestLoadPackageLazy_GetPackage_raceSmoke(t *testing.T) {

	modFile := testModuleFile(t, "example")
	loader, err := NewAutonomousPackageLoader(modFile)
	if err != nil {
		t.Fatalf("loader: %v", err)
	}

	dir := t.TempDir()
	loader.resolver.resolveCacheMu.Lock()
	loader.resolver.resolveCache["example/empty"] = dir
	loader.resolver.resolveCacheMu.Unlock()

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			_, _ = loader.LoadPackageLazy("example/empty")
			_, _ = loader.GetPackage("example/empty")
		})
	}
	wg.Wait()
}
