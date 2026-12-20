package main

import (
	"strings"
	"testing"
)

func TestFit(t *testing.T) {
	if got := fit("short"); got != "short" {
		t.Fatal("short output must pass through unchanged")
	}
	got := fit(strings.Repeat("é", maxResult+500)) // multi-byte: must cut by characters
	if !strings.Contains(got, "[cut: 500 more characters") || !strings.HasPrefix(got, strings.Repeat("é", maxResult)+"\n") {
		t.Fatalf("bad cut: %q", got[len(got)-60:])
	}
}
