// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path"
	"path/filepath"
	"strings"

	"tgp/internal/model"
)

func (r *transportRenderer) RenderTransportVersion() (err error) {

	versionPath := path.Join(r.outDir, "version.go")

	srcFile := NewSrcFile(filepath.Base(r.outDir))
	// VersionASTg — версия генератора; ContractVersion — версия контрактов (@tg version).
	srcFile.Const().Id("VersionASTg").Op("=").Lit(r.project.Version)
	if version := r.contractVersion(); version != "" {
		srcFile.Line().Const().Id("ContractVersion").Op("=").Lit(version)
	}

	return srcFile.Save(versionPath)
}

// contractVersion — версия из аннотации @tg version (первая заданная среди контрактов).
func (r *transportRenderer) contractVersion() (version string) {

	for _, contract := range r.contractsSorted() {
		if v := strings.TrimSpace(model.GetAnnotationValue(r.project, contract, nil, nil, model.TagVersion)); v != "" {
			return v
		}
	}
	return ""
}
