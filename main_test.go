package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionDefaultsToDev(t *testing.T) {
	if version != "dev" {
		t.Fatalf("version = %q; want %q", version, "dev")
	}
}

func TestPrintVersion(t *testing.T) {
	origVersion := version
	defer func() { version = origVersion }()

	version = "v0.1.0"
	var buf bytes.Buffer

	printVersion(&buf)

	got := buf.String()
	if !strings.Contains(got, "sortvault version v0.1.0") {
		t.Fatalf("printVersion() = %q; want to contain %q", got, "sortvault version v0.1.0")
	}
}
