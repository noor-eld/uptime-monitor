// Package checker tests whether websites are up and how quickly they respond.
package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// DefaultTimeout is how long one site has to respond.
const DefaultTimeout = 10 * time.Second

// Result is the outcome of checking one URL.
// A struct is like a Python dataclass.
type Result struct {
	URL          string
	Up           bool
	StatusCode   int // 0 if there was no usable response
	ResponseTime time.Duration
	CheckedAt    time.Time
	Err          error // nil (like None) if a response arrived
}

// Checker checks URLs. Its lowercase fields are private to this package.
type Checker struct {
	client  *http.Client // * means a pointer: a reference to a shared object
	timeout time.Duration
}

// New returns a Checker. Go has no constructors, so a New function is the custom.
func New(timeout time.Duration) *Checker {
	// .(*http.Transport) is a type assertion: "treat this value as that type".
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// A new connection every time keeps response times comparable.
	transport.DisableKeepAlives = true

	// & creates the struct and gives back a pointer to it.
	return &Checker{
		client:  &http.Client{Transport: transport},
		timeout: timeout,
	}
}

// Check requests one URL. The (c *Checker) before the name makes this a method;
// c plays the role of self.
//
// A failure is reported in Result.Err, because a site being down is a normal result.
func (c *Checker) Check(ctx context.Context, url string) (result Result) {
	// "result" is named in the signature, so a bare return sends it back.
	result = Result{URL: url, CheckedAt: time.Now()}

	// The context carries the deadline. cancel frees its timer, and defer
	// runs it when this function ends, like a finally block.
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	// := declares a new variable and infers its type.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Err = err
		return
	}

	// Errors are returned, not raised, so each one is checked where it happens.
	start := time.Now()
	resp, err := c.client.Do(req)
	result.ResponseTime = time.Since(start)
	if err != nil {
		result.Err = err
		return
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.Up = resp.StatusCode >= 200 && resp.StatusCode < 300
	return
}

// CheckAll checks every URL at the same time.
// Results are in the same order as urls.
func (c *Checker) CheckAll(ctx context.Context, urls []string) []Result {
	// []Result is a slice (a list). make creates it at its final length.
	results := make([]Result, len(urls))

	var wg sync.WaitGroup
	// range is like enumerate(urls): it gives the index and the value.
	for i, url := range urls {
		// wg.Go starts a goroutine, which runs alongside the loop.
		// Each one writes only to its own slot, so no lock is needed.
		wg.Go(func() {
			results[i] = c.Check(ctx, url)
		})
	}
	wg.Wait() // like awaiting asyncio.gather

	return results
}
