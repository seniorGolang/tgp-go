package main

import (
	"fmt"
	"slices"
	"strings"

	"tgp/core"
	"tgp/core/i18n"
	"tgp/internal/cdb"
	"tgp/internal/model"
)

func selectRef(idx *cdb.Index) (refStr string, err error) {

	refs := cdb.ListRefs(idx)
	if len(refs) == 0 {
		err = fmt.Errorf("%s", i18n.Msg("contracts db empty"))
		return
	}

	var selected []string
	selected, err = core.InteractiveSelect(i18n.Msg("Select project (project@version)"), refs, false, nil)
	if err != nil {
		return
	}
	if len(selected) == 0 {
		err = fmt.Errorf("%s", i18n.Msg("no project selected"))
		return
	}

	refStr = selected[0]
	return
}

// selectGroup выбирает группу контрактов версии: явно заданная через опцию,
// единственная сохранённая выбирается автоматически, иначе интерактивный выбор.
func selectGroup(meta cdb.VersionMeta, requested string) (group string, err error) {

	groups := cdb.ListGroups(meta)
	if len(groups) == 0 {
		err = fmt.Errorf("%s", i18n.Msg("stored version has no contract groups"))
		return
	}

	if requested != "" {
		group = cdb.NormalizeGroupName(requested)
		if !slices.Contains(groups, group) {
			err = fmt.Errorf("%s: %q (%s: %s)", i18n.Msg("unknown contract group"), group, i18n.Msg("available"), strings.Join(groups, ", "))
			return
		}
		return
	}

	if len(groups) == 1 {
		group = groups[0]
		return
	}

	var selected []string
	selected, err = core.InteractiveSelect(i18n.Msg("Select contracts group"), groups, false, nil)
	if err != nil {
		return
	}
	if len(selected) == 0 {
		err = fmt.Errorf("%s", i18n.Msg("no contract group selected"))
		return
	}

	group = selected[0]
	return
}

func selectContracts(project *model.Project) (contractNames []string, err error) {

	if len(project.Contracts) == 0 {
		return
	}

	options := make([]string, 0, len(project.Contracts))
	for _, contract := range project.Contracts {
		options = append(options, contract.Name)
	}

	var selected []string
	selected, err = core.InteractiveSelect(i18n.Msg("Select contracts"), options, true, options)
	if err != nil {
		return
	}
	if len(selected) == 0 {
		err = fmt.Errorf("%s", i18n.Msg("no contracts selected"))
		return
	}

	contractNames = selected
	return
}
