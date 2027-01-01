// Command monitor is the entry point of the uptime monitor.
package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	if err := run(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// run takes its output as a parameter so that tests can capture it.
func run(out io.Writer) error {
	_, err := fmt.Fprintln(out, "uptime monitor: nothing to check yet")
	return err
}
