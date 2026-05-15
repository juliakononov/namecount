package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// Exit codes:
//   - 0: success
//   - 1: runtime error (e.g. cannot open file, I/O failure)
//   - 2: invalid arguments
func run(args []string, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	fs := flag.NewFlagSet("namecount", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: namecount [flags] <filename>")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "Flags:")
		fs.PrintDefaults()
	}

	sortByFreq := fs.Bool("sort", false, "sort by frequency descending (default: alphabetical by name)")
	topN := fs.Int("top", 0, "show only top N results (0 = all)")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *topN < 0 {
		fmt.Fprintln(stderr, "top must be non-negative")
		return 2
	}

	filename := fs.Arg(0)
	f, err := os.Open(filename)
	if err != nil {
		logger.Error("cannot open file", "file", filename, "err", err.Error())
		return 1
	}
	defer f.Close()

	counts, err := Count(f)
	if err != nil {
		logger.Error("failed to count names", "file", filename, "err", err.Error())
		return 1
	}

	var results []NameCount
	if *sortByFreq {
		results = SortByFrequency(counts)
	} else {
		results = SortAlphabetical(counts)
	}

	if *topN > 0 && *topN < len(results) {
		results = results[:*topN]
	}

	bw := bufio.NewWriter(stdout)

	for _, result := range results {
		fmt.Fprintf(bw, "%s:%d\n", result.Name, result.Count)
	}

	if err := bw.Flush(); err != nil {
		logger.Error("failed to flush output", "error", err)
		return 1
	}
	return 0
}