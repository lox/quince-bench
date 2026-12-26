// Command quince-bench serves source evidence, judges claims or scores saved judgments.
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
	model := flag.String("judge", "", "judge one case with this model instead of scoring saved judgments")
	endpoint := flag.String("endpoint", "", "full Chat Completions URL for -judge")
	port := flag.String("lookup", "", "serve one case's source and draft checks on a loopback MCP port; write a private journal to stdout")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: quince-bench < reviews.json
       QUINCE_BENCH_REPO=GIT_DIR quince-bench -judge MODEL -endpoint URL < case.json
       QUINCE_BENCH_REPO=GIT_DIR quince-bench -lookup PORT < case.json > turns.jsonl`)
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 0 || (*model == "") != (*endpoint == "") || (*port != "" && *model != "") {
		flag.Usage()
		os.Exit(2)
	}
	var err error
	switch {
	case *port != "":
		err = serveLookup(os.Stdin, os.Stdout, *port)
	case *model != "":
		err = judge(os.Stdin, os.Stdout, *model, *endpoint)
	default:
		err = run(os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "quince-bench:", err)
		os.Exit(1)
	}
}

func decode(in io.Reader, dst any) error {
	dec := json.NewDecoder(in)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("unexpected trailing data")
	}
	return nil
}

func run(in io.Reader, out io.Writer) error {
	var batch []review
	if err := decode(in, &batch); err != nil {
		return fmt.Errorf("read reviews: %w", err)
	}
	if len(batch) == 0 {
		return errors.New("expected at least one review")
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
