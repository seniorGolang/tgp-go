// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package tags

import (
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"tgp/internal/common"
)

const (
	mark = "@tg"
)

type DocTags map[string]string

func (tags DocTags) MarshalJSON() (bytes []byte, err error) {

	if len(tags) == 0 {
		return json.Marshal(nil)
	}
	// Пустые строки в тегах сериализуем как true (булево значение в JSON).
	result := make(map[string]any)
	for k, v := range tags {
		if v == "" {
			result[k] = true
		} else {
			result[k] = v
		}
	}
	return json.Marshal(result)
}

func (tags *DocTags) UnmarshalJSON(data []byte) (err error) {

	var raw map[string]any
	if err = json.Unmarshal(data, &raw); err != nil {
		return
	}
	// Булевы true из JSON обратно в пустую строку в DocTags.
	if *tags == nil {
		*tags = make(DocTags)
	}

	for k, v := range raw {
		switch val := v.(type) {
		case bool:
			if val {
				(*tags)[k] = ""
			} else {
				(*tags)[k] = "false"
			}
		case string:
			(*tags)[k] = val
		default:
			(*tags)[k] = fmt.Sprintf("%v", val)
		}
	}
	return
}

func (tags DocTags) Merge(t DocTags) DocTags {

	if tags == nil {
		tags = make(DocTags)
	}

	maps.Copy(tags, t)
	return tags
}

func ParseTags(docs []string) (tags DocTags) {

	tags = make(DocTags)

	textLines := make(map[string][]string)

	for _, doc := range docs {

		doc = strings.TrimSpace(strings.TrimPrefix(doc, "//"))

		if strings.HasPrefix(doc, mark) {

			values, _ := TagScanner(doc[len(mark):])

			for k, v := range values {

				if _, found := tags[k]; found {
					if v == "" {
						continue
					}
					if tags[k] == "" {
						tags[k] = v
					} else {
						tags[k] += "," + v
					}
				} else {
					tags[k] = v
				}
			}
		}
	}

	for key, value := range tags {

		if !strings.HasPrefix(value, "#") {
			continue
		}

		for textKey, text := range textLines {
			if value == textKey {
				tags[key] = strings.Join(text, "\n")
			}
		}
	}
	return
}

func (tags DocTags) IsSet(tagName string) (found bool) {

	_, found = tags[tagName]
	return
}

func (tags DocTags) Contains(word string) (found bool) {

	for key := range tags {
		if strings.Contains(key, word) {
			return true
		}
	}
	return
}

func (tags DocTags) ToDocs() (docs []string) {

	for key, value := range tags {
		docs = append(docs, fmt.Sprintf("// %s %s=`%v`", mark, key, value))
	}
	return
}

func (tags DocTags) Sub(prefix string) (subTags DocTags) {

	prefix += "."
	subTags = make(DocTags)
	for key, value := range tags {
		if after, ok := strings.CutPrefix(key, prefix); ok {
			subTags[after] = value
		}
	}
	return
}

// Without возвращает копию тегов без указанных ключей; для пустых тегов — nil.
func (tags DocTags) Without(keys ...string) (filtered DocTags) {

	if len(tags) == 0 {
		return nil
	}

	filtered = make(DocTags, len(tags))
	maps.Copy(filtered, tags)
	for _, key := range keys {
		delete(filtered, key)
	}
	return filtered
}

func (tags DocTags) Set(tagName string, values ...string) {
	tags[tagName] = strings.Join(values, ",")
}

func (tags DocTags) Value(tagName string, defValue ...string) (value string) {

	var found bool
	if value, found = tags[tagName]; !found {
		value = strings.Join(defValue, " ")
	}
	return
}

func (tags DocTags) ValueInt(tagName string, defValue ...int) (value int) {

	if len(defValue) != 0 {
		value = defValue[0]
	}
	if textValue, found := tags[tagName]; found {
		if newValue, err := strconv.Atoi(textValue); err == nil {
			return newValue
		}
	}
	return
}

func (tags DocTags) ValueBool(tagName string, defValue ...bool) (value bool) {

	if len(defValue) != 0 {
		value = defValue[0]
	}
	if textValue, found := tags[tagName]; found {
		if newValue, err := strconv.ParseBool(textValue); err == nil {
			return newValue
		}
	}
	return
}

func (tags DocTags) ToKeys(tagName, separator string, defValue ...string) map[string]int {
	return common.SliceStringToMap(strings.Split(tags.Value(tagName, defValue...), separator))
}

func (tags DocTags) ToMap(tagName, separator, splitter string, defValue ...string) (m map[string]string) {

	m = make(map[string]string)

	pairs := strings.SplitSeq(tags.Value(tagName, defValue...), separator)

	for pair := range pairs {
		if kv := strings.Split(pair, splitter); len(kv) == 2 {
			m[kv[0]] = kv[1]
		}
	}
	return
}

func (tags DocTags) contains(tagName string) (found bool) { //nolint:unused
	_, found = tags[tagName]
	return
}
