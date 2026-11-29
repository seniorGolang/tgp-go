// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"strings"
	"testing"
	"time"

	"tgp/internal/mcp/runtime"
)

func TestSealOpenState(t *testing.T) {

	key := []byte("test-key-32-bytes-padding!!!!!!")
	state, err := runtime.SealState(key, map[string]any{"n": 1}, time.Minute)
	if err != nil || state == "" {
		t.Fatalf("seal: %v", err)
	}
	payload, err := runtime.OpenState(key, state)
	if err != nil || !strings.Contains(string(payload), `"n":1`) {
		t.Fatalf("open: %s %v", payload, err)
	}
	if _, err = runtime.OpenState(key, "bad.state"); err == nil {
		t.Fatal("expected open failure")
	}
	if _, err = runtime.OpenState([]byte("other"), state); err == nil {
		t.Fatal("expected mac failure")
	}
}
