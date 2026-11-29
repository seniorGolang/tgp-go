// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"encoding/json"
	"strings"
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestJSONSchemaMarshal(t *testing.T) {

	schema := runtime.JSONSchema{
		Type: "object",
		Properties: map[string]runtime.JSONSchema{
			"text": {Type: "string", Header: "Region"},
		},
		Required:             []string{"text"},
		AdditionalProperties: false,
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, want := range []string{
		`"type":"object"`,
		`"text"`,
		`"x-mcp-header":"Region"`,
		`"additionalProperties":false`,
		`"required":["text"]`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}

func TestCompleteResultMarshal(t *testing.T) {

	raw, err := json.Marshal(runtime.CompleteResult{
		ResultType: runtime.ResultComplete,
		Completion: runtime.Completion{Values: []string{"berlin"}, HasMore: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, `"completion"`) || !strings.Contains(body, `"berlin"`) || !strings.Contains(body, `"hasMore":true`) {
		t.Fatalf("unexpected: %s", body)
	}
}
