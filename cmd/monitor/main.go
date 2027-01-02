// Command monitor checks the URLs given as arguments and prints the results.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/noor-eld/uptime-monitor/internal/checker"
)

func main() {
	// os.Args[1:] is like sys.argv[1:].
	if err := run(context.Background(), os.Stdout, os.Args[1:]); err != nil {
		log.Fatal(err) // prints the error and exits with status 1
	}
}

// run takes its output as an io.Writer so that tests can capture it. An
// interface like this works by duck typing: anything with a Write method fits.
//
// A site being down is not an error here; only a failure of the program is.
func run(ctx context.Context, out io.Writer, urls []string) error {
	if len(urls) == 0 {
		return errors.New("usage: monitor URL [URL...]")
	}

	results := checker.New(checker.DefaultTimeout).CheckAll(ctx, urls)

	// _ discards the index, which is not needed.
	for _, result := range results {
		if _, err := fmt.Fprintln(out, format(result)); err != nil {
			return err
		}
	}
	return nil
}

// format turns a result into one line of text.
func format(r checker.Result) string {
	state := "DOWN"
	if r.Up {
		state = "UP"
	}
	// %-4s pads to 4 characters, like f"{state:<4}" in Python.
	line := fmt.Sprintf("%-4s  %3d  %8v  %s", state, r.StatusCode, r.ResponseTime.Round(time.Millisecond), r.URL)
	if r.Err != nil {
		line += "  (" + r.Err.Error() + ")"
	}
	return line
}
