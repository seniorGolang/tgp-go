// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"path/filepath"
	"sort"
	"strings"

	. "github.com/dave/jennifer/jen" //nolint:staticcheck,revive

	"tgp/internal/model"
)

func (r *Renderer) renderSkills() (err error) {

	var paths []string
	seen := map[string]struct{}{}
	for _, contract := range r.contracts {
		for _, path := range model.ContractMCPSkillsPaths(r.project, contract) {
			if _, ok := seen[path]; ok {
				continue
			}
			seen[path] = struct{}{}
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	baseDir := strings.TrimSpace(r.project.ContractsDir)
	if baseDir == "" {
		baseDir = "."
	}
	var bundles []skillBundle
	if bundles, err = loadSkillBundles(baseDir, paths); err != nil {
		return err
	}
	source := newSrcFile(r.pkgName)
	source.Comment("buildSkillCatalog собирает статические Agent Skills (io.modelcontextprotocol/skills).")
	source.Func().Id("buildSkillCatalog").Params().Params(Id("catalog").Op("*").Id("SkillCatalog"), Id("err").Error()).BlockFunc(func(group *Group) {
		group.Id("catalog").Op("=").Id("NewSkillCatalog").Call()
		for _, bundle := range bundles {
			r.emitSkillAdd(group, bundle)
		}
		group.Return()
	})
	// имя не совпадает с runtime-файлом skills.go: рендер шёл после WriteRuntime
	// и затирал каталог (skillSource, SkillCatalog, EnableSkills)
	return source.Save(filepath.Join(r.outDir, "skillsbundle.go"))
}

func (r *Renderer) emitSkillAdd(group *Group, bundle skillBundle) {

	uris := make([]string, 0, len(bundle.Files))
	for uri := range bundle.Files {
		uris = append(uris, uri)
	}
	sort.Strings(uris)
	group.If(Id("err").Op("=").Id("catalog").Dot("Add").Call(
		Lit(bundle.URI),
		mapExpr(bundle.Frontmatter),
		Map(String()).Index().Byte().Values(DictFunc(func(dict Dict) {
			for _, uri := range uris {
				dict[Lit(uri)] = Id("[]byte").Call(Lit(string(bundle.Files[uri])))
			}
		})),
		Map(String()).String().Values(DictFunc(func(dict Dict) {
			for _, uri := range uris {
				dict[Lit(uri)] = Lit(bundle.Mimes[uri])
			}
		})),
		Lit(false),
	), Id("err").Op("!=").Nil()).Block(
		Return(),
	)
}

func (r *Renderer) skillsEnabled() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtSkills(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) skillsDirectoryRead() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtSkillsDir(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) tasksEnabled() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtTasks(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) uiEnabled() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtUI(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) oauthCCEnabled() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtOAuthCC(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) enterpriseAuthEnabled() (ok bool) {

	for _, contract := range r.contracts {
		if model.ContractMCPExtEnterpriseAuth(r.project, contract) {
			return true
		}
	}
	return false
}

func (r *Renderer) protectedResourceRaw() (raw string) {

	for _, contract := range r.contracts {
		raw = model.ContractMCPResourceMetadata(r.project, contract)
		if raw != "" {
			return raw
		}
	}
	return ""
}

func (r *Renderer) hasStaticSkills() (ok bool) {

	for _, contract := range r.contracts {
		if len(model.ContractMCPSkillsPaths(r.project, contract)) > 0 {
			return true
		}
	}
	return false
}

func (r *Renderer) emitEnableExtensions(group *Group) {

	if r.skillsEnabled() {
		dirRead := r.skillsDirectoryRead()
		if r.hasStaticSkills() {
			group.Var().Id("skillCatalog").Op("*").Id("SkillCatalog")
			group.Var().Id("skillErr").Error()
			group.If(List(Id("skillCatalog"), Id("skillErr")).Op("=").Id("buildSkillCatalog").Call(), Id("skillErr").Op("!=").Nil()).Block(
				Id("panic").Call(Id("skillErr")),
			)
			group.Id("server").Dot("engine").Dot("EnableSkills").Call(Id("skillCatalog"), Lit(dirRead))
		} else {
			group.Id("server").Dot("engine").Dot("EnableSkills").Call(Id("NewSkillCatalog").Call(), Lit(dirRead))
		}
	}
	if r.hasKind(model.MCPKindSkillsList) {
		group.Id("server").Dot("engine").Dot("ListSkills").Op("=").Id("server").Dot("listSkills")
	}
	if r.hasKind(model.MCPKindSkillGet) {
		group.Id("server").Dot("engine").Dot("GetSkill").Op("=").Id("server").Dot("getSkill")
	}
	if r.hasKind(model.MCPKindDirectory) {
		group.Id("server").Dot("engine").Dot("ListDirectory").Op("=").Id("server").Dot("listDirectory")
	}
	if r.tasksEnabled() {
		group.Id("server").Dot("engine").Dot("EnableTasks").Call(Id("server").Dot("engine").Dot("tasks"))
	}
	if r.uiEnabled() {
		group.Id("server").Dot("engine").Dot("EnableUI").Call()
	}
	if r.oauthCCEnabled() {
		group.Id("server").Dot("engine").Dot("EnableOAuthClientCredentials").Call()
	}
	if r.enterpriseAuthEnabled() {
		group.Id("server").Dot("engine").Dot("EnableEnterpriseAuth").Call()
	}
	if raw := r.protectedResourceRaw(); raw != "" {
		if strings.HasPrefix(strings.TrimSpace(raw), "{") {
			group.Var().Id("prm").Id("ProtectedResource")
			group.If(Id("err").Op(":=").Qual("encoding/json", "Unmarshal").Call(Id("[]byte").Call(Lit(raw)), Op("&").Id("prm")), Id("err").Op("!=").Nil()).Block(
				Id("panic").Call(Qual("fmt", "Errorf").Call(Lit("mcp-resource-metadata: %w"), Id("err"))),
			)
			group.Id("server").Dot("engine").Dot("SetProtectedResource").Call(Id("prm"))
		} else {
			group.Id("server").Dot("engine").Dot("SetProtectedResource").Call(Id("ProtectedResource").Values(Dict{
				Id("Resource"):               Lit(raw),
				Id("BearerMethodsSupported"): Index().String().Values(Lit("header")),
			}))
		}
	}
}
