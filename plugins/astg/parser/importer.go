// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package parser

import (
	"fmt"
	"go/types"
	"log/slog"
	"sync"

	"tgp/core/i18n"
)

type FileSystemImporter struct {
	loader          *AutonomousPackageLoader
	cache           map[string]*types.Package
	mu              sync.RWMutex
	lazyMode        bool
	requiredImports map[string]bool
}

func (i *FileSystemImporter) Import(path string) (pkg *types.Package, err error) {

	i.mu.RLock()
	var ok bool
	if pkg, ok = i.cache[path]; ok {
		i.mu.RUnlock()
		return
	}
	i.mu.RUnlock()

	if path == "unsafe" {
		pkg = types.Unsafe
		i.mu.Lock()
		i.cache[path] = pkg
		i.mu.Unlock()
		return
	}

	if i.lazyMode {
		i.mu.RLock()
		isRequired := i.requiredImports[path]
		i.mu.RUnlock()

		if !isRequired {
			stubPkg := types.NewPackage(path, path)
			i.mu.Lock()
			i.cache[path] = stubPkg
			i.mu.Unlock()
			pkg = stubPkg
			return
		}
	}

	// Внешние пакеты: сначала export data тулчейна хоста; если она недоступна
	// (тулчейн обновлён и формат export data новее ридера плагина) — из исходников.
	if !i.loader.isLocalPackage(path) {
		if pkg, err = i.loader.importFromExportData(path); err != nil {
			slog.Debug(i18n.Msg("export data unavailable, falling back to source"),
				slog.String("package", path), slog.Any("error", err))

			var info *PackageInfo
			if info, err = i.loader.LoadPackageLazy(path); err != nil {
				return // обязательный импорт недоступен — наверх вместо пустого стаба
			}
			if info == nil || info.Types == nil {
				pkg, err = nil, fmt.Errorf("package %s loaded without types", path)
				return
			}
			pkg = info.Types
			err = nil
		}
		i.mu.Lock()
		i.cache[path] = pkg
		i.mu.Unlock()
		return
	}

	var info *PackageInfo
	info, ok = i.loader.GetPackage(path)

	if !ok {
		if info, err = i.loader.LoadPackageMinimal(path, i.requiredImports); err != nil {
			return
		}
	}
	if info == nil || info.Types == nil {
		err = fmt.Errorf("package %s loaded without types", path)
		return
	}

	i.mu.Lock()
	i.cache[path] = info.Types
	i.mu.Unlock()

	pkg = info.Types
	return
}
