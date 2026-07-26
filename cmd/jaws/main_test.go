package main

import (
	"bytes"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out, errOut bytes.Buffer

	if got := run([]string{"--version"}, &out, &errOut); got != int(EXIT_OK) {
		t.Fatalf("exit code = %d, want %d", got, int(EXIT_OK))
	}
	if out.Len() == 0 {
		t.Error("nothing written to stdout")
	}
}

func TestRunNoArgs(t *testing.T) {
	var out, errOut bytes.Buffer

	if got := run(nil, &out, &errOut); got != int(EXIT_USAGE) {
		t.Fatalf("exit code %d, want %d", got, EXIT_USAGE)
	}
}
