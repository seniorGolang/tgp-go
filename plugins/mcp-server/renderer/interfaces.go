// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
)

// renderInterfaces эмитит приватные интерфейсы контрактов в точке использования (пакет mcp),
// без импорта packages контрактов — иначе цикл contracts → mcp → contracts.
func (r *Renderer) renderInterfaces() (err error) {

	source := newSrcFile(r.pkgName)
	for _, contract := range r.contracts {
		r.emitContractInterface(source, contract)
	}
	return source.Save(filepath.Join(r.outDir, "interfaces.go"))
}

func (r *Renderer) emitContractInterface(source *GoFile, contract *model.Contract) {

	iface := lowerFirst(contract.Name)
	source.Commentf("%s — локальный контракт сервиса %s (wiring без импорта packages контрактов).", iface, contract.Name)
	source.Type().Id(iface).InterfaceFunc(func(group *Group) {
		for _, method := range contract.Methods {
			group.Id(method.Name).ParamsFunc(func(params *Group) {
				for _, arg := range method.Args {
					params.Id(arg.Name).Add(r.typeCode(&arg.TypeRef))
				}
			}).ParamsFunc(func(results *Group) {
				for _, result := range method.Results {
					results.Id(result.Name).Add(r.typeCode(&result.TypeRef))
				}
			})
		}
	})
	source.Line()
}
