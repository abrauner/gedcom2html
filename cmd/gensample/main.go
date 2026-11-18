// Command gensample writes a synthetic GEDCOM file, e.g. to try
// gedcom2html with a tree of a few thousand people.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/abrauner/gedcom2html/internal/sample"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr, time.Now().Year()); err != nil {
		if err != flag.ErrHelp {
			fmt.Fprintln(os.Stderr, "gensample:", err)
		}
		os.Exit(1)
	}
}

// run parses args and writes the synthetic GEDCOM file to out.
func run(args []string, out, log io.Writer, currentYear int) error {
	fs := flag.NewFlagSet("gensample", flag.ContinueOnError)
	fs.SetOutput(log)
	n := fs.Int("n", 3000, "number of people")
	seed := fs.Int64("seed", 1, "random seed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *n < 1 {
		return fmt.Errorf("-n must be positive")
	}
	return sample.Generate(out, *n, *seed, currentYear)
}
