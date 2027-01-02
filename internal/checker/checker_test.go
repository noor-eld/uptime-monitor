package checker

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// newServer starts a fake website on this machine for one test.
func newServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper() // report failures at the caller's line
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close) // like the teardown half of a pytest fixture
	return server
}

// status returns a handler that always replies with the given code.
func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { // _ ignores an argument
		w.WriteHeader(code)
	}
}

func TestCheckStatusCodes(t *testing.T) {
	// A table-driven test, like pytest.mark.parametrize.
	tests := []struct {
		name string
		code int
		up   bool
	}{
		{"ok", http.StatusOK, true},
		{"no content", http.StatusNoContent, true},
		{"not found", http.StatusNotFound, false},
		{"server error", http.StatusInternalServerError, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newServer(t, status(tt.code))

			got := New(DefaultTimeout).Check(context.Background(), server.URL)

			if got.Up != tt.up || got.StatusCode != tt.code || got.Err != nil {
				t.Errorf("got Up=%v StatusCode=%d Err=%v, want Up=%v StatusCode=%d Err=nil",
					got.Up, got.StatusCode, got.Err, tt.up, tt.code)
			}
			if got.URL != server.URL || got.CheckedAt.IsZero() {
				t.Errorf("got URL=%q CheckedAt=%v, want both set", got.URL, got.CheckedAt)
			}
		})
	}
}

func TestCheckFollowsRedirects(t *testing.T) {
	for _, code := range []int{http.StatusOK, http.StatusNotFound} {
		target := newServer(t, status(code))
		redirect := newServer(t, http.RedirectHandler(target.URL, http.StatusFound).ServeHTTP)

		got := New(DefaultTimeout).Check(context.Background(), redirect.URL)

		if got.StatusCode != code || got.Up != (code == http.StatusOK) {
			t.Errorf("redirect to %d: got StatusCode=%d Up=%v", code, got.StatusCode, got.Up)
		}
	}
}

func TestCheckMeasuresResponseTime(t *testing.T) {
	const delay = 50 * time.Millisecond
	server := newServer(t, func(http.ResponseWriter, *http.Request) {
		time.Sleep(delay)
	})

	got := New(DefaultTimeout).Check(context.Background(), server.URL)

	if got.ResponseTime < delay {
		t.Errorf("ResponseTime = %v, want at least %v", got.ResponseTime, delay)
	}
}

func TestCheckTimesOut(t *testing.T) {
	server := newServer(t, func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done() // wait until the client gives up
	})

	got := New(100*time.Millisecond).Check(context.Background(), server.URL)

	if got.Up || got.Err == nil {
		t.Errorf("got Up=%v Err=%v, want down with an error", got.Up, got.Err)
	}
}

func TestCheckUnreachable(t *testing.T) {
	closed := httptest.NewServer(status(http.StatusOK))
	closed.Close() // nothing is listening at this address now

	for _, url := range []string{closed.URL, "not a url", "://bad", ""} {
		got := New(DefaultTimeout).Check(context.Background(), url)

		if got.Up || got.Err == nil || got.StatusCode != 0 {
			t.Errorf("%q: got Up=%v StatusCode=%d Err=%v, want down with an error",
				url, got.Up, got.StatusCode, got.Err)
		}
	}
}

func TestCheckUsesNewConnectionEachTime(t *testing.T) {
	var connections atomic.Int32 // a counter that goroutines can safely share
	server := httptest.NewUnstartedServer(status(http.StatusOK))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)

	c := New(DefaultTimeout)
	c.Check(context.Background(), server.URL)
	c.Check(context.Background(), server.URL)

	if got := connections.Load(); got != 2 {
		t.Errorf("server saw %d connections, want 2", got)
	}
}

func TestCheckAllKeepsOrder(t *testing.T) {
	ok := newServer(t, status(http.StatusOK))
	broken := newServer(t, status(http.StatusInternalServerError))
	urls := []string{ok.URL, broken.URL, ok.URL}

	results := New(DefaultTimeout).CheckAll(context.Background(), urls)

	if len(results) != len(urls) {
		t.Fatalf("got %d results, want %d", len(results), len(urls))
	}
	wantUp := []bool{true, false, true}
	for i, got := range results {
		if got.URL != urls[i] || got.Up != wantUp[i] {
			t.Errorf("result %d: got URL=%q Up=%v, want URL=%q Up=%v",
				i, got.URL, got.Up, urls[i], wantUp[i])
		}
	}
}

func TestCheckAllRunsConcurrently(t *testing.T) {
	const sites = 3
	// No request is answered until all of them have arrived, so checking
	// one at a time would time out.
	var arrived sync.WaitGroup
	arrived.Add(sites)
	allArrived := make(chan struct{}) // a channel, used here as a one-off signal
	go func() {
		arrived.Wait()
		close(allArrived)
	}()

	server := newServer(t, func(_ http.ResponseWriter, r *http.Request) {
		arrived.Done()
		select { // waits for whichever happens first
		case <-allArrived:
		case <-r.Context().Done():
		}
	})

	results := New(2*time.Second).CheckAll(context.Background(), []string{server.URL, server.URL, server.URL})

	for i, got := range results {
		if !got.Up {
			t.Errorf("result %d is down: %v", i, got.Err)
		}
	}
}
