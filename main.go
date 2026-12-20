// Command quince-bench scores one batch of saved review judgments.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: quince-bench < reviews.json\nScore a JSON array of judged reviews and write JSON counts to stdout.")
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "quince-bench:", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	dec := json.NewDecoder(in)
	dec.DisallowUnknownFields()
	var batch []review
	if err := dec.Decode(&batch); err != nil {
		return fmt.Errorf("read reviews: %w", err)
	}
	if len(batch) == 0 {
		return errors.New("expected at least one review")
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("unexpected data after reviews")
	}
	var totals report
	seen := map[string]bool{}
	for _, r := range batch {
		if r.PR == "" || seen[r.PR] {
			return fmt.Errorf("empty or repeated PR %q", r.PR)
		}
		seen[r.PR] = true
		if err := r.validate(); err != nil {
			return fmt.Errorf("PR %q: %w", r.PR, err)
		}
		totals.add(r)
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(totals)
}
