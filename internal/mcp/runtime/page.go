// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"strconv"
	"strings"
)

const defaultListPageSize = 0 // 0 = без нарезки (весь список, без nextCursor)

// DecodeCursor разбирает opaque cursor списка (десятичный offset).
func DecodeCursor(cursor string) (offset int, err error) {

	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return 0, nil
	}
	if offset, err = strconv.Atoi(cursor); err != nil || offset < 0 {
		return 0, InvalidParams("invalid cursor", map[string]any{"cursor": cursor})
	}
	return offset, nil
}

// EncodeCursor кодирует offset в cursor.
func EncodeCursor(offset int) (cursor string) {

	if offset <= 0 {
		return ""
	}
	return strconv.Itoa(offset)
}

// PageBounds возвращает полуинтервал [start,end) и nextCursor для списка длины total.
func PageBounds(total int, cursor string, pageSize int) (start int, end int, next string, err error) {

	if start, err = DecodeCursor(cursor); err != nil {
		return
	}
	if start > total {
		return 0, 0, "", InvalidParams("cursor out of range", map[string]any{"cursor": cursor})
	}
	if pageSize <= 0 || start+pageSize >= total {
		end = total
		return
	}
	end = start + pageSize
	next = EncodeCursor(end)
	return
}
