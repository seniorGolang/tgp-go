// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime_test

import (
	"testing"

	"tgp/internal/mcp/runtime"
)

func TestPageBounds(t *testing.T) {

	start, end, next, err := runtime.PageBounds(5, "", 2)
	if err != nil || start != 0 || end != 2 || next != "2" {
		t.Fatalf("page1: %d %d %q %v", start, end, next, err)
	}
	start, end, next, err = runtime.PageBounds(5, "2", 2)
	if err != nil || start != 2 || end != 4 || next != "4" {
		t.Fatalf("page2: %d %d %q %v", start, end, next, err)
	}
	start, end, next, err = runtime.PageBounds(5, "4", 2)
	if err != nil || start != 4 || end != 5 || next != "" {
		t.Fatalf("page3: %d %d %q %v", start, end, next, err)
	}
	if _, _, _, err = runtime.PageBounds(5, "bad", 2); err == nil {
		t.Fatal("expected invalid cursor")
	}
	if _, _, _, err = runtime.PageBounds(5, "9", 2); err == nil {
		t.Fatal("expected out of range")
	}
	start, end, next, err = runtime.PageBounds(3, "", 0)
	if err != nil || start != 0 || end != 3 || next != "" {
		t.Fatalf("unlimited: %d %d %q %v", start, end, next, err)
	}
}
