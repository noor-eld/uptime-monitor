package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var out strings.Builder

	if err := run(&out); err != nil {
		t.Fatalf("run() returned error: %v", err)
	}

	want := "uptime monitor: nothing to check yet\n"
	if got := out.String(); got != want {
		t.Errorf("run() wrote %q, want %q", got, want)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRunReportsWriteError(t *testing.T) {
	if err := run(failingWriter{}); err == nil {
		t.Error("run() returned nil, want an error")
	}
}
