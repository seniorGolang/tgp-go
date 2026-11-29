// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package renderer

import (
	"strings"

	"tgp/internal/model"
	"tgp/internal/tags"
)

func argRequired(project *model.Project, contract *model.Contract, method *model.Method, arg *model.Variable) (required bool) {

	if arg == nil {
		return false
	}
	return arg.NumberOfPointers == 0 && !model.IsAnnotationSet(project, contract, method, arg, "omitempty")
}

func fieldRequired(field *model.StructField) (required bool) {

	if field == nil {
		return false
	}
	tag := tags.StructFieldJSONTag(field.Tags)
	return !strings.Contains(tag, "omitempty") && field.NumberOfPointers == 0
}

func toolRequiredKeys(project *model.Project, method *model.Method) (keys []string) {

	return newSchemaBuilder(project).inputSchemaForMethod(method).Required
}
