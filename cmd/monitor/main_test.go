package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/noor-eld/uptime-monitor/internal/checker"
)

func TestRunPrintsEachResult(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	var out strings.Builder // collects text, like io.StringIO

	err := run(context.Background(), &out, []string{server.URL})

	if err != nil {
		t.Fatalf("run() returned error: %v", err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "DOWN  404") || !strings.HasSuffix(got, server.URL+"\n") {
		t.Errorf("run() wrote %q", got)
	}
}

func TestRunNeedsURLs(t *testing.T) {
	var out strings.Builder

	if err := run(context.Background(), &out, nil); err == nil {
		t.Error("run() returned nil, want a usage error")
	}
}

// failingWriter has a Write method, so it counts as an io.Writer.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRunReportsWriteError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	if err := run(context.Background(), failingWriter{}, []string{server.URL}); err == nil {
		t.Error("run() returned nil, want an error")
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		name   string
		result checker.Result
		want   string
	}{
		{
			name:   "up",
			result: checker.Result{URL: "https://example.com", Up: true, StatusCode: 200, ResponseTime: 123 * time.Millisecond},
			want:   "UP    200     123ms  https://example.com",
		},
		{
			name:   "no response",
			result: checker.Result{URL: "https://example.com", ResponseTime: 10 * time.Second, Err: errors.New("timed out")},
			want:   "DOWN    0       10s  https://example.com  (timed out)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(tt.result); got != tt.want {
				t.Errorf("format() = %q, want %q", got, tt.want)
			}
		})
	}
}
