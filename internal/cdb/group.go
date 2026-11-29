// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package cdb

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// NormalizeGroupName приводит путь пакета контрактов к имени группы:
// "./contracts/external" → "contracts.external", пустое значение → "default".
func NormalizeGroupName(group string) (name string) {

	group = strings.Trim(strings.TrimSpace(group), "./")
	if group == "" {
		return versionDefault
	}
	name = strings.ReplaceAll(group, "/", ".")
	name = regexp.MustCompile(`[\\:*?"<>|\s]+`).ReplaceAllString(name, "-")
	name = strings.Trim(name, "-.")
	if name == "" {
		return versionDefault
	}
	return
}

// ListGroups возвращает отсортированный список групп контрактов версии.
func ListGroups(meta VersionMeta) (groups []string) {

	groups = make([]string, 0, len(meta.Groups))
	for group := range meta.Groups {
		groups = append(groups, group)
	}
	sort.Strings(groups)
	return
}

// ResolveGroup возвращает путь к снапшоту группы контрактов версии.
func ResolveGroup(meta VersionMeta, group string) (projectFile string, err error) {

	groupMeta, ok := meta.Groups[NormalizeGroupName(group)]
	if !ok {
		err = fmt.Errorf("contract group not found: %q (available: %s)", group, strings.Join(ListGroups(meta), ", "))
		return
	}
	projectFile = groupMeta.ProjectFile
	return
}
