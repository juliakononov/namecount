package main

import (
	"slices"
	"strings"
)

type NameCount struct {
	Name  string
	Count int
}

func SortAlphabetical(counts map[string]int) []NameCount {
	entries := toSlice(counts)

	slices.SortFunc(entries, func(a, b NameCount) int {
		return strings.Compare(a.Name, b.Name)
	})

	return entries
}

func SortByFrequency(counts map[string]int) []NameCount {
	entries := toSlice(counts)

	slices.SortFunc(entries, func(a, b NameCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}

		return strings.Compare(a.Name, b.Name)
	})

	return entries
}

func toSlice(counts map[string]int) []NameCount {
	entries := make([]NameCount, 0, len(counts))

	for name, count := range counts {
		entries = append(entries, NameCount{
			Name:  name,
			Count: count,
		})
	}

	return entries
}