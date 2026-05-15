package main

import (
	"bufio"
	"io"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Count reads names from r and counts normalized names.
// Names are trimmed, converted to NFC form and lowercased.
func Count(r io.Reader) (map[string]int, error) {
	scanner := bufio.NewScanner(r)
	counts := make(map[string]int)

	for scanner.Scan() {
		name := normalize(scanner.Text())

		if name == "" {
			continue
		}

		counts[name]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return counts, nil
}

func normalize(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = norm.NFC.String(s)
	s = strings.ToLower(s)
	return s
}