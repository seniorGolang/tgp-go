// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// skillSource — каталог skills (точка использования, приватный контракт зависимости).
type skillSource interface {
	List(ctx context.Context, cursor string) (skills []Skill, nextCursor string, err error)
	Get(ctx context.Context, uri string) (skill Skill, err error)
	Read(ctx context.Context, uri string) (contents []ResourceContents, found bool, err error)
	Children(ctx context.Context, uri string) (resources []Resource, err error)
}

// SkillsListFunc — динамический skills/list.
type SkillsListFunc func(ctx context.Context, cursor string, meta RequestMeta) (skills []Skill, nextCursor string, err error)

// SkillGetFunc — динамический skills/get.
type SkillGetFunc func(ctx context.Context, uri string, meta RequestMeta) (skill Skill, err error)

// SkillCatalog — статический каталог skills с байтами файлов.
type SkillCatalog struct {
	skills []Skill
	files  map[string]skillBytes
	dirs   map[string][]Resource
}

type skillBytes struct {
	mime string
	data []byte
}

// NewSkillCatalog создаёт пустой каталог.
func NewSkillCatalog() (catalog *SkillCatalog) {

	return &SkillCatalog{
		files: map[string]skillBytes{},
		dirs:  map[string][]Resource{},
	}
}

// Add добавляет skill с файлами. resources="dynamic" если files пуст и dynamic=true.
func (c *SkillCatalog) Add(uri string, frontmatter map[string]any, files map[string][]byte, mimeByURI map[string]string, dynamic bool) (err error) {

	if c == nil {
		return errors.New("skill catalog is nil")
	}
	if uri == "" {
		return errors.New("skill uri is required")
	}
	if frontmatter == nil {
		frontmatter = map[string]any{}
	}
	entry := Skill{URI: uri, Frontmatter: frontmatter}
	if dynamic {
		entry.Resources = "dynamic"
	} else {
		manifest := make([]SkillFile, 0, len(files))
		var uris []string
		for fileURI := range files {
			uris = append(uris, fileURI)
		}
		sort.Strings(uris)
		for _, fileURI := range uris {
			data := files[fileURI]
			digest := sha256Hex(data)
			manifest = append(manifest, SkillFile{
				URI:    fileURI,
				Digest: "sha256:" + digest,
				Size:   int64(len(data)),
			})
			mime := "text/markdown"
			if mimeByURI != nil && mimeByURI[fileURI] != "" {
				mime = mimeByURI[fileURI]
			}
			c.files[fileURI] = skillBytes{mime: mime, data: append([]byte{}, data...)}
			c.indexDirectory(fileURI, mime, int64(len(data)))
		}
		entry.Resources = manifest
	}
	c.skills = append(c.skills, entry)
	return nil
}

func (c *SkillCatalog) indexDirectory(fileURI string, mime string, size int64) {

	current := fileURI
	currentMime := mime
	currentSize := size
	for {
		parent := parentURI(current)
		if parent == "" {
			return
		}
		list := c.dirs[parent]
		if !containsResourceURI(list, current) {
			c.dirs[parent] = append(list, Resource{
				URI:      current,
				Name:     baseURI(current),
				MimeType: currentMime,
				Size:     currentSize,
			})
		}
		current = parent
		currentMime = MIMEDir
		currentSize = 0
	}
}

func (c *SkillCatalog) List(ctx context.Context, cursor string) (skills []Skill, nextCursor string, err error) {

	_ = ctx
	items := append([]Skill{}, c.skills...)
	var start, end int
	if start, end, nextCursor, err = PageBounds(len(items), cursor, 0); err != nil {
		return
	}
	skills = items[start:end]
	return
}

func (c *SkillCatalog) Get(ctx context.Context, uri string) (skill Skill, err error) {

	_ = ctx
	for _, item := range c.skills {
		if item.URI == uri {
			return item, nil
		}
	}
	err = InvalidParams("unknown skill uri", nil)
	return
}

func (c *SkillCatalog) Read(ctx context.Context, uri string) (contents []ResourceContents, found bool, err error) {

	_ = ctx
	file, ok := c.files[uri]
	if !ok {
		return nil, false, nil
	}
	contents = []ResourceContents{{
		URI:      uri,
		MimeType: file.mime,
		Text:     string(file.data),
	}}
	return contents, true, nil
}

func (c *SkillCatalog) Children(ctx context.Context, uri string) (resources []Resource, err error) {

	_ = ctx
	uri = strings.TrimSuffix(uri, "/")
	list, ok := c.dirs[uri]
	if !ok {
		err = InvalidParams("unknown directory uri", nil)
		return
	}
	resources = append([]Resource{}, list...)
	sort.SliceStable(resources, func(i int, j int) bool {
		return resources[i].URI < resources[j].URI
	})
	return
}

// EnableSkills включает io.modelcontextprotocol/skills.
func (s *Engine) EnableSkills(source skillSource, directoryRead bool) {

	s.skills = source
	settings := map[string]any{}
	if directoryRead {
		settings["directoryRead"] = true
	}
	s.setExtension(ExtSkills, settings)
	s.ensureResourcesCapability()
	s.registerMethod("skills/list", s.handleSkillsList)
	s.registerMethod("skills/get", s.handleSkillsGet)
	if directoryRead {
		s.registerMethod("resources/directory/read", s.handleDirectoryRead)
	}
	s.wrapSkillRead()
	s.mergeSkillResources()
}

func (s *Engine) wrapSkillRead() {

	if s.skills == nil {
		return
	}
	prev := s.ReadResource
	s.ReadResource = func(ctx context.Context, uri string, meta RequestMeta) (contents []ResourceContents, err error) {
		var found bool
		if contents, found, err = s.skills.Read(ctx, uri); err != nil {
			return
		}
		if found {
			return contents, nil
		}
		if prev == nil {
			return nil, InvalidParams("unknown resource uri", nil)
		}
		return prev(ctx, uri, meta)
	}
}

func (s *Engine) mergeSkillResources() {

	catalog, ok := s.skills.(*SkillCatalog)
	if !ok || catalog == nil {
		return
	}
	existing := map[string]struct{}{}
	for _, item := range s.Resources {
		existing[item.URI] = struct{}{}
	}
	var uris []string
	for uri := range catalog.files {
		uris = append(uris, uri)
	}
	sort.Strings(uris)
	for _, uri := range uris {
		if _, exists := existing[uri]; exists {
			continue
		}
		file := catalog.files[uri]
		s.Resources = append(s.Resources, Resource{
			URI:      uri,
			Name:     baseURI(uri),
			MimeType: file.mime,
			Size:     int64(len(file.data)),
		})
	}
}

func (s *Engine) handleSkillsList(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	if s.ListSkills != nil {
		var params struct {
			Cursor string `json:"cursor"`
		}
		_ = json.Unmarshal(msg.Params, &params)
		var skills []Skill
		var next string
		if skills, next, err = s.ListSkills(ctx, params.Cursor, meta); err != nil {
			return err
		}
		return s.replySkillsList(emitter, msg.ID, skills, next)
	}
	if s.skills == nil {
		return MethodNotFound("skills/list")
	}
	var params struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(msg.Params, &params)
	var skills []Skill
	var next string
	if skills, next, err = s.skills.List(ctx, params.Cursor); err != nil {
		return err
	}
	return s.replySkillsList(emitter, msg.ID, skills, next)
}

func (s *Engine) replySkillsList(emitter Emitter, id json.RawMessage, skills []Skill, next string) (err error) {

	if skills == nil {
		skills = []Skill{}
	}
	return s.replyResult(emitter, id, ListSkillsResult{
		ResultType: ResultComplete,
		Skills:     skills,
		NextCursor: next,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func (s *Engine) handleSkillsGet(ctx context.Context, msg Message, meta RequestMeta, emitter Emitter) (err error) {

	var params struct {
		URI string `json:"uri"`
	}
	if err = json.Unmarshal(msg.Params, &params); err != nil || params.URI == "" {
		return InvalidParams("skills/get requires uri", nil)
	}
	var skill Skill
	switch {
	case s.GetSkill != nil:
		if skill, err = s.GetSkill(ctx, params.URI, meta); err != nil {
			return err
		}
	case s.skills != nil:
		if skill, err = s.skills.Get(ctx, params.URI); err != nil {
			return err
		}
	default:
		return MethodNotFound("skills/get")
	}
	return s.replyResult(emitter, msg.ID, GetSkillResult{
		ResultType: ResultComplete,
		Skill:      skill,
		TTLMs:      s.TTLMs,
		CacheScope: s.CacheScope,
		Meta:       s.withServerMeta(nil),
	})
}

func sha256Hex(data []byte) (digest string) {

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func parentURI(uri string) (parent string) {

	uri = strings.TrimSuffix(uri, "/")
	idx := strings.LastIndex(uri, "/")
	if idx <= 0 {
		schemeEnd := strings.Index(uri, "://")
		if schemeEnd >= 0 && idx == schemeEnd+2 {
			return ""
		}
		if idx < 0 {
			return ""
		}
	}
	parent = uri[:idx]
	if strings.HasSuffix(parent, ":/") || strings.HasSuffix(parent, "://") {
		return ""
	}
	return parent
}

func baseURI(uri string) (name string) {

	uri = strings.TrimSuffix(uri, "/")
	idx := strings.LastIndex(uri, "/")
	if idx < 0 || idx+1 >= len(uri) {
		return uri
	}
	return uri[idx+1:]
}

func containsResourceURI(list []Resource, uri string) (ok bool) {

	for _, item := range list {
		if item.URI == uri {
			return true
		}
	}
	return false
}
