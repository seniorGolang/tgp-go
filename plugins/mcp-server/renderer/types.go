// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"strings"

	"github.com/dave/jennifer/jen"

	"tgp/internal/model"
)

func (r *Renderer) typeCode(ref *model.TypeRef) (code jen.Code) {

	if ref == nil {
		return jen.Any()
	}
	base := r.baseTypeCode(ref)
	for range ref.NumberOfPointers {
		base = jen.Op("*").Add(base)
	}
	if ref.IsEllipsis {
		return jen.Op("...").Add(base)
	}
	if ref.IsSlice {
		return jen.Index().Add(base)
	}
	if ref.ArrayLen > 0 {
		return jen.Index(jen.Lit(ref.ArrayLen)).Add(base)
	}
	if ref.MapKey != nil && ref.MapValue != nil {
		return jen.Map(r.typeCode(ref.MapKey)).Add(r.typeCode(ref.MapValue))
	}
	return base
}

func (r *Renderer) baseTypeCode(ref *model.TypeRef) (code jen.Code) {

	switch ref.TypeID {
	case "string", "bool", "byte", "rune", "any", "error",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64":
		return jen.Id(ref.TypeID)
	case "context:Context":
		return jen.Qual("context", "Context")
	}
	if typ := r.project.Types[ref.TypeID]; typ != nil {
		if typ.TypeName != "" && r.isLocalPkg(typ.ImportPkgPath) {
			return jen.Id(typ.TypeName)
		}
		if typ.ImportPkgPath != "" && typ.TypeName != "" {
			return jen.Qual(typ.ImportPkgPath, typ.TypeName)
		}
		if typ.TypeName != "" {
			return jen.Id(typ.TypeName)
		}
	}
	if pkg, name, ok := strings.Cut(ref.TypeID, ":"); ok && pkg != "" && name != "" {
		if r.isLocalPkg(pkg) {
			return jen.Id(name)
		}
		return jen.Qual(pkg, name)
	}
	return jen.Any()
}

// pkgImportPath — import path сгенерированного пакета (module + outputRelPath).
func (r *Renderer) pkgImportPath() (pkgPath string) {

	module := strings.TrimSpace(r.targetModulePath)
	rel := strings.Trim(strings.TrimSpace(strings.ReplaceAll(r.outputRelPath, "\\", "/")), "/")
	if module == "" {
		return rel
	}
	if rel == "" || rel == "." {
		return module
	}
	return module + "/" + rel
}

func (r *Renderer) isLocalPkg(pkgPath string) (ok bool) {

	local := r.pkgImportPath()
	return local != "" && strings.TrimSpace(pkgPath) == local
}
