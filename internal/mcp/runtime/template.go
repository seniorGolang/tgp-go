// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"strings"
)

// MatchURITemplate сопоставляет uri с шаблоном вида scheme://{a}/x/{b}.
func MatchURITemplate(template string, uri string) (vars map[string]string, ok bool) {

	templateParts := splitURIParts(template)
	uriParts := splitURIParts(uri)
	if len(templateParts) != len(uriParts) {
		return nil, false
	}
	vars = map[string]string{}
	for index := range templateParts {
		tpl := templateParts[index]
		val := uriParts[index]
		if strings.HasPrefix(tpl, "{") && strings.HasSuffix(tpl, "}") && len(tpl) > 2 {
			vars[tpl[1:len(tpl)-1]] = val
			continue
		}
		if tpl != val {
			return nil, false
		}
	}
	return vars, true
}

func splitURIParts(value string) (parts []string) {

	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	var buf strings.Builder
	inBrace := false
	flush := func() {
		if buf.Len() == 0 {
			return
		}
		parts = append(parts, buf.String())
		buf.Reset()
	}
	for _, r := range value {
		switch r {
		case '{':
			flush()
			inBrace = true
			buf.WriteRune(r)
		case '}':
			buf.WriteRune(r)
			inBrace = false
			flush()
		case '/', ':', '@', '?', '#':
			if inBrace {
				buf.WriteRune(r)
				continue
			}
			flush()
			parts = append(parts, string(r))
		default:
			buf.WriteRune(r)
		}
	}
	flush()
	return parts
}
